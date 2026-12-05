package domain

import (
	"app/data"
	"app/domain/validators"
	"errors"
	"strings"
)

func GetBulletin(id int) *data.Bulletin {
	b, err := data.GetBulletinById(connection, id)
	if err == nil {
		return b
	}
	return nil
}

func ValidateBulletin(title string, descritpion string, price float32, count int) error {
	errs := make([]error, 0)
	if validators.CheckEmptyTitle(title) {
		errs = append(errs, TitleIsEmpty)
	} else if validators.CheckLongTitle(title) {
		errs = append(errs, TitleIsLong)
	}
	if validators.CheckEmptyDescription(descritpion) {
		errs = append(errs, DescriptionIsEmpty)
	} else if validators.CheckLongDescription(descritpion) {
		errs = append(errs, DescriptionIsLong)
	}
	if validators.CheckInvalidPrice(price) {
		errs = append(errs, PriceIsInvalid)
	}
	if validators.CheckInvalidCount(count) {
		errs = append(errs, CountIsInvalid)
	}
	return errors.Join(errs...)
}

func CreateBulletin(title string, descritpion string, price float32, count int, userId int) (*data.Bulletin, error) {
	title = strings.TrimSpace(title)
	descritpion = strings.TrimSpace(descritpion)
	err := ValidateBulletin(title, descritpion, price, count)
	if err != nil {
		return nil, err
	}
	return data.CreateBulletin(connection, title, descritpion, price, uint(count), userId)
}

func OwnsBulletin(bulletinId int, userId int) (*data.Bulletin, bool) {
	bulletin, err := data.GetBulletinById(connection, bulletinId)
	if err != nil {
		return nil, false
	}
	return bulletin, bulletin.UserId == userId
}
func UpdateBulletin(bulletin *data.Bulletin) error {
	return connection.Save(bulletin).Error
}

func EditBulletin(bulletinId int, userId int, title string, descritpion string, price float32, count int) (*data.Bulletin, error) {
	bulletin, owns := OwnsBulletin(bulletinId, userId)
	if bulletin == nil {
		return nil, BulletinNotFound
	}
	if !owns {
		return nil, BulletinAccessDenied
	}
	title = strings.TrimSpace(title)
	descritpion = strings.TrimSpace(descritpion)
	err := ValidateBulletin(title, descritpion, price, count)
	if err != nil {
		return nil, err
	}
	bulletin.Title = title
	bulletin.Description = descritpion
	bulletin.Price = price
	bulletin.Count = uint(count)
	err = UpdateBulletin(bulletin)
	if err != nil {
		return nil, err
	}
	return bulletin, nil
}

func DeleteBulletinById(id int) error {
	return connection.Delete(&data.Bulletin{}, id).Error
}

func DeleteBulletin(bulletinId int, userId int) error {
	bulletin, owns := OwnsBulletin(bulletinId, userId)
	if bulletin == nil {
		return BulletinNotFound
	}
	if !owns {
		return BulletinAccessDenied
	}
	return DeleteBulletinById(bulletin.Id)
}

func AdminDeleteBulletin(bulletinId int) error {
	bulletin := GetBulletin(bulletinId)
	if bulletin == nil {
		return BulletinNotFound
	}
	return DeleteBulletinById(bulletin.Id)
}

func GetBulletins() *[]data.Bulletin {
	bulletins, err := data.GetBulletins(connection)
	if err != nil {
		return nil
	}
	return bulletins
}

func GetUserBulletins(userId int) *[]data.Bulletin {
	bulletin, err := data.GetUserBulletins(connection, userId)
	if err != nil {
		return nil
	}
	return bulletin
}
