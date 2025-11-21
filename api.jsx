// src/api.js
const API_BASE = 'http://localhost:8080/api';

export async function signup(user) {
  return fetch(`${API_BASE}/signup`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(user)
  }).then(res => res.json());
}

export async function login(user) {
  return fetch(`${API_BASE}/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(user)
  }).then(res => res.json());
}

export async function getItems() {
  return fetch(`${API_BASE}/items`).then(res => res.json());
}

export async function addItemToCart(data) {
  return fetch(`${API_BASE}/cart/add`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data)
  }).then(res => res.json());
}

export async function getCart(user_id) {
  return fetch(`${API_BASE}/cart/${user_id}`).then(res => res.json());
}

export async function checkout(user_id) {
  return fetch(`${API_BASE}/checkout`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ user_id })
  }).then(res => res.json());
}

export async function getOrders(user_id) {
  return fetch(`http://localhost:8080/users/${user_id}/orders`).then(res => res.json());
}
