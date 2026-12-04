import axios from 'axios'

// No endpoints or authentication assumptions are made until the backend contract is available.
export const api = axios.create({ baseURL: import.meta.env.VITE_API_BASE_URL || undefined, timeout: 15000 })
