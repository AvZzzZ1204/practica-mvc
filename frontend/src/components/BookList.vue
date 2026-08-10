<template>
  <div>
    <h2>📖 Libros</h2>
    <div class="grid">
      <div v-for="book in books" :key="book.ID" class="card">
        <h4>{{ book.title }}</h4>
        <p><strong>Autor:</strong> {{ book.author }}</p>
        <p><strong>ISBN:</strong> {{ book.isbn }}</p>
        <p>
          <span class="badge" :class="book.available ? 'badge-success' : 'badge-danger'">
            {{ book.available ? 'Disponible' : 'Prestado' }}
          </span>
        </p>
        <div class="actions">
          <button @click="openEditBook(book)" class="btn-edit">✏️ Editar</button>
          <button @click="deleteBook(book.ID)" class="btn-delete">🗑️ Eliminar</button>
        </div>
      </div>
    </div>

    <h3>➕ Añadir libro</h3>
    <form @submit.prevent="addBook">
      <input v-model="newBook.title" placeholder="Título" required />
      <input v-model="newBook.author" placeholder="Autor" required />
      <input v-model="newBook.isbn" placeholder="ISBN" required />
      <button type="submit">Añadir</button>
    </form>

    <!-- Modal de edición -->
    <div v-if="editingBook" class="modal-overlay" @click.self="closeEditBook">
      <div class="modal">
        <h3>✏️ Editar libro</h3>
        <form @submit.prevent="updateBook">
          <input v-model="editBookData.title" placeholder="Título" required />
          <input v-model="editBookData.author" placeholder="Autor" required />
          <input v-model="editBookData.isbn" placeholder="ISBN" required />
          <div class="modal-actions">
            <button type="submit">Guardar</button>
            <button type="button" @click="closeEditBook">Cancelar</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script>
import api from '../api'

export default {
  data() {
    return {
      books: [],
      newBook: { title: '', author: '', isbn: '' },
      editingBook: false,
      editBookData: { ID: null, title: '', author: '', isbn: '' },
    }
  },
  mounted() {
    this.loadBooks()
  },
  methods: {
    async loadBooks() {
      try {
        const res = await api.getBooks()
        this.books = res.data
      } catch (err) {
        alert('Error cargando libros: ' + err.message)
      }
    },
    async addBook() {
      try {
        await api.createBook(this.newBook)
        this.newBook = { title: '', author: '', isbn: '' }
        await this.loadBooks()
      } catch (err) {
        alert('Error al añadir libro: ' + err.message)
      }
    },
    openEditBook(book) {
      this.editingBook = true
      this.editBookData = { ...book } // copia
    },
    closeEditBook() {
      this.editingBook = false
      this.editBookData = { ID: null, title: '', author: '', isbn: '' }
    },
    async updateBook() {
      try {
        await api.updateBook(this.editBookData.ID, this.editBookData)
        this.closeEditBook()
        await this.loadBooks()
      } catch (err) {
        alert('Error al actualizar: ' + err.message)
      }
    },
    async deleteBook(id) {
      if (!confirm('¿Estás seguro de eliminar este libro?')) return
      try {
        await api.deleteBook(id)
        await this.loadBooks()
      } catch (err) {
        alert('Error al eliminar: ' + err.message)
      }
    },
  },
}
</script>   

<style scoped>
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 1rem;
  margin: 1rem 0;
}
.card {
  background: #f8f9fa;
  border: 1px solid #dee2e6;
  border-radius: 8px;
  padding: 1rem;
}
.card h4 { margin-bottom: 0.5rem; }
.card p { margin: 0.3rem 0; font-size: 0.9rem; color: #495057; }
.badge {
  display: inline-block;
  padding: 0.2rem 0.6rem;
  border-radius: 20px;
  font-size: 0.75rem;
  font-weight: bold;
}
.badge-success { background: #d4edda; color: #155724; }
.badge-danger { background: #f8d7da; color: #721c24; }
form {
  display: flex;
  gap: 0.5rem;
  flex-wrap: wrap;
  margin: 1rem 0;
}
input, button {
  padding: 0.5rem 1rem;
  border: 1px solid #ccc;
  border-radius: 6px;
  font-size: 1rem;
}
button {
  background: #0f3460;
  color: white;
  border: none;
  cursor: pointer;
}
button:hover { background: #1a5276; }
.actions {
  margin-top: 0.8rem;
  display: flex;
  gap: 0.5rem;
}
.btn-edit, .btn-delete {
  padding: 0.3rem 0.8rem;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 0.85rem;
}
.btn-edit {
  background: #f0c27f;
  color: #1a1a2e;
}
.btn-delete {
  background: #dc3545;
  color: white;
}
.modal-overlay {
  position: fixed;
  top: 0; left: 0; width: 100%; height: 100%;
  background: rgba(0,0,0,0.5);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 1000;
}
.modal {
  background: white;
  padding: 2rem;
  border-radius: 12px;
  min-width: 300px;
}
.modal-actions {
  display: flex;
  gap: 0.5rem;
  margin-top: 1rem;
}
</style>