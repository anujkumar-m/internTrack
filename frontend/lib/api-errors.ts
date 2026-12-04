import axios from 'axios'

export function getApiError(error: unknown, fallback: string): string {
  if (axios.isAxiosError(error)) {
    const status = error.response?.status
    const data: unknown = error.response?.data
    const message = data && typeof data === 'object' && 'message' in data && typeof data.message === 'string' ? data.message.trim() : ''
    if (status === 401) return message || 'Sign-in failed or your session expired. Please sign in again.'
    if (status === 403) return message || 'You do not have permission to perform this action.'
    if (status === 404) return message || 'The requested record could not be found.'
    if (status === 409) return message || 'This action conflicts with the current record. Refresh and try again.'
    if (message) return message
    if (!error.response) return 'Unable to reach the server. Check your connection and try again.'
    return fallback
  }
  return error instanceof Error && error.message ? error.message : fallback
}
