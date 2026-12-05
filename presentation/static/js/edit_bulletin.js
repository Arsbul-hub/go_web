import { getBulletin, editBulletin, showErrors } from "/static/js/api.js"

const form = document.getElementById("bulletin_form")
const errors = document.getElementById("errors")
const id = new URLSearchParams(window.location.search).get("id")

getBulletin(id, bulletin => {
  form.elements.title.value = bulletin.title
  form.elements.description.value = bulletin.description
  form.elements.price.value = bulletin.price
  form.elements.count.value = bulletin.count
}, error => showErrors(errors, error))

form.addEventListener("submit", event => {
  event.preventDefault()
  const data = new FormData(form)
  editBulletin(id, data.get("title"), data.get("description"), data.get("price"), data.get("count"),
    () => { window.location.href = "/bulletins" },
    error => showErrors(errors, error))
})
