package bulletins_routes

import (
	"app/data"
	"app/domain"
	"app/presentation"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type bulletinRequest struct {
	Id          int      `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Price       *float64 `json:"price"`
	Count       *int     `json:"count"`
}

type deleteRequest struct {
	BulletinId int `json:"bulletin_id"`
}

type bulletinResponse struct {
	Id          int     `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float32 `json:"price"`
	Count       uint    `json:"count"`
	UserId      int     `json:"user_id"`
	Username    string  `json:"username"`
	CanEdit     bool    `json:"can_edit"`
	CanDelete   bool    `json:"can_delete"`
}

var validationMessages = []struct {
	err     error
	message string
}{
	{domain.TitleIsEmpty, "Название не может быть пустым"},
	{domain.TitleIsLong, "Название слишком длинное, максимум " + strconv.Itoa(data.MAX_BULLETIN_TITLE) + " символов"},
	{domain.DescriptionIsEmpty, "Описание не может быть пустым"},
	{domain.DescriptionIsLong, "Описание слишком длинное, максимум " + strconv.Itoa(data.MAX_BULLETIN_DESCRIPTION) + " символов"},
	{domain.PriceIsInvalid, "Цена должна быть числом не меньше 0"},
	{domain.CountIsInvalid, "Количество должно быть целым числом не меньше 0"},
}

func getBulletinId(r *http.Request) (int, error) {
	if v := r.URL.Query().Get("id"); v != "" {
		return strconv.Atoi(v)
	}
	if v := mux.Vars(r)["id"]; v != "" {
		return strconv.Atoi(v)
	}
	return 0, strconv.ErrSyntax
}

func readJSON(w http.ResponseWriter, r *http.Request, payload interface{}) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	err := json.NewDecoder(r.Body).Decode(payload)
	if err != nil {
		presentation.WriteErrors(w, http.StatusBadRequest, "Некорректные данные: проверьте цену и количество")
		return false
	}
	return true
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.BulletinNotFound):
		presentation.WriteErrors(w, http.StatusNotFound, "Объявление не найдено")
	case errors.Is(err, domain.BulletinAccessDenied):
		presentation.WriteErrors(w, http.StatusForbidden, "Нельзя изменять или удалять чужие объявления")
	case errors.Is(err, domain.ValidationError):
		messages := make([]string, 0)
		for _, item := range validationMessages {
			if errors.Is(err, item.err) {
				messages = append(messages, item.message)
			}
		}
		presentation.WriteErrors(w, http.StatusBadRequest, messages...)
	default:
		presentation.WriteErrors(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
	}
}

func parseNumbers(request bulletinRequest) (float32, int) {
	price, count := float32(-1), -1
	if request.Price != nil {
		price = float32(*request.Price)
	}
	if request.Count != nil {
		count = *request.Count
	}
	return price, count
}

func usernameOf(userId int, names map[int]string) string {
	name, ok := names[userId]
	if !ok {
		user := domain.GetUser(userId)
		if user != nil {
			name = user.Username
		}
		names[userId] = name
	}
	return name
}

func toResponse(bulletin data.Bulletin, userId int, admin bool, names map[int]string) bulletinResponse {
	canEdit := bulletin.UserId == userId
	return bulletinResponse{
		Id:          bulletin.Id,
		Title:       bulletin.Title,
		Description: bulletin.Description,
		Price:       bulletin.Price,
		Count:       bulletin.Count,
		UserId:      bulletin.UserId,
		Username:    usernameOf(bulletin.UserId, names),
		CanEdit:     canEdit,
		CanDelete:   canEdit || admin,
	}
}

func BulletinsPage(w http.ResponseWriter, r *http.Request) {
	presentation.Render(w, r, "bulletins.html", presentation.Page{})
}

func AddBulletinPage(w http.ResponseWriter, r *http.Request) {
	presentation.Render(w, r, "add_bulletin.html", presentation.Page{})
}

func EditBulletinPage(w http.ResponseWriter, r *http.Request) {
	presentation.Render(w, r, "edit_bulletin.html", presentation.Page{})
}

func AddBulletin(w http.ResponseWriter, r *http.Request) {
	var request bulletinRequest
	if !readJSON(w, r, &request) {
		return
	}
	userId := presentation.GetUserId(r)
	price, count := parseNumbers(request)

	bulletin, err := domain.CreateBulletin(request.Title, request.Description, price, count, userId)
	if err != nil {
		writeError(w, err)
		return
	}
	presentation.WriteJSON(w, http.StatusCreated, toResponse(*bulletin, userId, presentation.IsAdmin(r), map[int]string{}))
}

func EditBulletin(w http.ResponseWriter, r *http.Request) {
	var request bulletinRequest
	if !readJSON(w, r, &request) {
		return
	}
	userId := presentation.GetUserId(r)
	price, count := parseNumbers(request)

	bulletin, err := domain.EditBulletin(request.Id, userId, request.Title, request.Description, price, count)
	if err != nil {
		writeError(w, err)
		return
	}
	presentation.WriteJSON(w, http.StatusOK, toResponse(*bulletin, userId, presentation.IsAdmin(r), map[int]string{}))
}

func DeleteBulletin(w http.ResponseWriter, r *http.Request) {
	var request deleteRequest
	if !readJSON(w, r, &request) {
		return
	}
	userId := presentation.GetUserId(r)

	err := domain.DeleteBulletin(request.BulletinId, userId)
	if err != nil {
		writeError(w, err)
		return
	}
	presentation.WriteJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func AdminDeleteBulletin(w http.ResponseWriter, r *http.Request) {
	var request deleteRequest
	if !readJSON(w, r, &request) {
		return
	}

	err := domain.AdminDeleteBulletin(request.BulletinId)
	if err != nil {
		writeError(w, err)
		return
	}
	presentation.WriteJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func GetBulletin(w http.ResponseWriter, r *http.Request) {
	userId := presentation.GetUserId(r)

	id, err := getBulletinId(r)
	if err != nil {
		presentation.WriteErrors(w, http.StatusBadRequest, "Некорректный id объявления")
		return
	}

	bulletin, owns := domain.OwnsBulletin(id, userId)
	if bulletin == nil {
		writeError(w, domain.BulletinNotFound)
		return
	}
	if !owns {
		writeError(w, domain.BulletinAccessDenied)
		return
	}
	presentation.WriteJSON(w, http.StatusOK, toResponse(*bulletin, userId, presentation.IsAdmin(r), map[int]string{}))
}

func Bulletins(w http.ResponseWriter, r *http.Request) {
	userId := presentation.GetUserId(r)

	var bulletins *[]data.Bulletin
	if r.URL.Query().Get("mine") == "1" {
		bulletins = domain.GetUserBulletins(userId)
	} else {
		bulletins = domain.GetBulletins()
	}
	if bulletins == nil {
		presentation.WriteErrors(w, http.StatusInternalServerError, "Не удалось получить объявления")
		return
	}

	admin := presentation.IsAdmin(r)
	names := map[int]string{}
	items := make([]bulletinResponse, 0, len(*bulletins))
	for _, bulletin := range *bulletins {
		items = append(items, toResponse(bulletin, userId, admin, names))
	}
	presentation.WriteJSON(w, http.StatusOK, map[string]interface{}{"is_admin": admin, "bulletins": items})
}

func RegisterRoutes(handler *mux.Router) {
	router := handler.NewRoute().Subrouter()
	router.Use(presentation.RequireLogin)
	router.HandleFunc("/bulletins", BulletinsPage).Methods("GET")
	router.HandleFunc("/add_bulletin", AddBulletinPage).Methods("GET")
	router.HandleFunc("/edit_bulletin", EditBulletinPage).Methods("GET")

	api := handler.PathPrefix("/api/bulletins").Subrouter()
	api.Use(presentation.RequireLogin)
	api.HandleFunc("/get_bulletins", Bulletins).Methods("GET")
	api.HandleFunc("/get_bulletin", GetBulletin).Methods("GET")
	api.HandleFunc("/add_bulletin", AddBulletin).Methods("POST")
	api.HandleFunc("/edit_bulletin", EditBulletin).Methods("PUT")
	api.HandleFunc("/delete_bulletin", DeleteBulletin).Methods("DELETE")

	admin := handler.PathPrefix("/api/admin").Subrouter()
	admin.Use(presentation.RequireAdmin)
	admin.HandleFunc("/delete_bulletin", AdminDeleteBulletin).Methods("DELETE")
}
