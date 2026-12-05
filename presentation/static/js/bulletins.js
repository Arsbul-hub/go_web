import { getBulletinsList, deleteBulletin, adminDeleteBulletin, showErrors } from "/static/js/api.js"

const list = document.getElementById("bulletins")
const errors = document.getElementById("errors")
const adminForm = document.getElementById("admin_delete_form")
const mine = new URLSearchParams(window.location.search).get("mine") === "1"

if (mine) document.getElementById("page_title").textContent = "Мои объявления"

function addLine(parent, tag, text) {
  const element = document.createElement(tag)
  element.textContent = text
  parent.appendChild(element)
}

function renderBulletin(bulletin) {
  const card = document.createElement("div")
  card.className = "card"
  addLine(card, "small", `id: ${bulletin.id}`)
  addLine(card, "h3", bulletin.title)
  addLine(card, "p", bulletin.description)
  addLine(card, "p", `Цена: ${bulletin.price}`)
  addLine(card, "p", `Количество: ${bulletin.count}`)
  addLine(card, "p", `Автор: ${bulletin.username}`)

  if (bulletin.can_edit) {
    const edit = document.createElement("a")
    edit.href = `/edit_bulletin?id=${bulletin.id}`
    edit.textContent = "Редактировать "
    card.appendChild(edit)
  }
  if (bulletin.can_delete) {
    const button = document.createElement("button")
    button.textContent = "Удалить"
    button.addEventListener("click", () => {
      if (!confirm("Удалить объявление?")) return
      const remove = bulletin.can_edit ? deleteBulletin : adminDeleteBulletin
      remove(bulletin.id, load, error => showErrors(errors, error))
    })
    card.appendChild(button)
  }
  return card
}

function load() {
  getBulletinsList(mine, data => {
    errors.replaceChildren()
    list.replaceChildren()
    if (data.bulletins.length == 0) addLine(list, "p", "Объявлений нет")
    for (const bulletin of data.bulletins) list.appendChild(renderBulletin(bulletin))
  }, error => showErrors(errors, error))
}

if (adminForm) {
  adminForm.addEventListener("submit", event => {
    event.preventDefault()
    const id = Number(new FormData(adminForm).get("bulletin_id"))
    adminDeleteBulletin(id, () => { adminForm.reset(); load() }, error => showErrors(errors, error))
  })
}

load()
