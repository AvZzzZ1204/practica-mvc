import axios from 'axios'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL || '/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
})

export default {
  // Libros
  getBooks() { return api.get('/books') },
  createBook(data) { return api.post('/books', data) },
  updateBook(id, data) { return api.put(`/books/${id}`, data) },
  deleteBook(id) { return api.delete(`/books/${id}`) },

  // Socios
  getMembers() { return api.get('/members') },
  createMember(data) { return api.post('/members', data) },
  updateMember(id, data) { return api.put(`/members/${id}`, data) },
  deleteMember(id) { return api.delete(`/members/${id}`) },

  // Préstamos
  getActiveLoans(memberId) { return api.get(`/members/${memberId}/loans`) },
  getActiveLoansByEmail(email) { return api.get(`/members/email/${email}/loans`) },
  createLoan(data) { return api.post('/loans', data) },
  returnLoan(loanId, data = {}) { return api.put(`/loans/${loanId}/return`, data) },
}