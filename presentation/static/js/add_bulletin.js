import { addBulletin, showErrors } from "/static/js/api.js"

const form = document.getElementById("bulletin_form")
const errors = document.getElementById("errors")

form.addEventListener("submit", event => {
  event.preventDefault()
  const data = new FormData(form)
  addBulletin(data.get("title"), data.get("description"), data.get("price"), data.get("count"),
    () => { window.location.href = "/bulletins" },
    error => showErrors(errors, error))
})
