export function fetchAPI(endpoint, method = 'GET', body = null, on_response, on_error) {
  const options = {
    method,
    headers: {
      "Content-Type": "application/json",
    }
  };

  if (body) options.body = JSON.stringify(body);

  fetch(`/api/${endpoint}`, options).then(async response => {
    const data = await response.json()
    if (!response.ok) {
      on_error(data)
    } else {
      on_response(data)
    }
  }).catch(error => {
    on_error({ "errors": [error.message] })
  })
}

export function showErrors(element, data) {
  element.replaceChildren()
  const errors = data.errors || ["Неизвестная ошибка"]
  for (const error of errors) {
    const p = document.createElement("p")
    p.className = "error"
    p.textContent = error
    element.appendChild(p)
  }
}

const toNumber = value => value === "" || value === null ? null : Number(value)

export const getBulletinsList = (mine, on_response, on_error) => fetchAPI(mine ? "bulletins/get_bulletins?mine=1" : "bulletins/get_bulletins", "GET", null, on_response, on_error)

export const getBulletin = (id, on_response, on_error) => fetchAPI(`bulletins/get_bulletin?id=${encodeURIComponent(id)}`, "GET", null, on_response, on_error)

export const addBulletin = (title, description, price, count, on_response, on_error) => fetchAPI("bulletins/add_bulletin", "POST", {
  "title": title,
  "description": description,
  "price": toNumber(price),
  "count": toNumber(count),
}, on_response, on_error)

export const editBulletin = (id, title, description, price, count, on_response, on_error) => fetchAPI("bulletins/edit_bulletin", "PUT", {
  "id": Number(id),
  "title": title,
  "description": description,
  "price": toNumber(price),
  "count": toNumber(count),
}, on_response, on_error)

export const deleteBulletin = (bulletin_id, on_response, on_error) => fetchAPI("bulletins/delete_bulletin", "DELETE", { "bulletin_id": bulletin_id }, on_response, on_error)

export const adminDeleteBulletin = (bulletin_id, on_response, on_error) => fetchAPI("admin/delete_bulletin", "DELETE", { "bulletin_id": bulletin_id }, on_response, on_error)
