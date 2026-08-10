<template>
  <div>
    <h2>📦 Préstamos activos</h2>
    <div>
      <label>Email del socio: 
        <input v-model="memberEmail" type="email" placeholder="ejemplo@correo.com"/>
      </label>
      <button @click="loadLoans(true)" :disabled="isLoading">
        {{ isLoading ? 'Cargando...' : 'Cargar' }}
      </button>
    </div>

    <div class="grid" v-if="loans.length > 0">
      <div v-for="loan in loans" :key="loan.ID" class="card">
        <h4>Préstamo #{{ loan.ID }}</h4>
        <p><strong>Libro:</strong> {{ loan.Book?.title || loan.BookID }}</p>
        <p><strong>Socio:</strong> {{ loan.Member?.name || loan.MemberID }}</p>
        <p><strong>Préstamo:</strong> {{ formatDate(loan.loan_date) }}</p>
        <p><strong>Devolución:</strong> {{ formatDate(loan.due_date) }}</p>
        <p>
          <span class="badge" :class="loan.status === 'active' ? 'badge-success' : 'badge-danger'">
            {{ loan.status}}  
          </span>
        </p>
        <p v-if="loan.fine > 0"><strong>Multa:</strong> ${{ loan.fine }}</p>
      </div>
    </div>
    <p v-else>No hay préstamos activos para este socio.</p>

    <h3>➕ Nuevo préstamo</h3>
    <form @submit.prevent="createLoan">
      <input v-model="newLoan.isbn" placeholder="ISBN del libro" required />
      <input v-model="newLoan.email" placeholder="Email del socio" required />
      <button type="submit">Prestar</button>
    </form>

    <h3>↩️ Devolver préstamo</h3>
    <form @submit.prevent="returnLoan">
      <input v-model.number="returnLoanId" type="number" placeholder="ID del préstamo" required />
      <div class="date-group">
        <label>
          <input type="checkbox" v-model="useCustomDate" />
          Usar fecha personalizada
        </label>
        <input
          v-if="useCustomDate"
          v-model="customReturnDate"
          type="datetime-local"
          :max="currentDateTime"
        />
        <span v-else>Se usará la fecha y hora actual</span>
      </div>
      <button type="submit">Devolver</button>
    </form>
  </div>
</template>

<script>
import api from '../api'

export default {
  data() {
    return {
      memberEmail: '',
      loans: [],
      isLoading: false,
      newLoan: { isbn: null, email: null },
      returnLoanId: null,
      useCustomDate: false,
      customReturnDate: '',
    }
  },
  mounted() {
    this.loadLoans(false)
  },
  computed: {
    currentDateTime() {
      // Formato requerido por input datetime-local: YYYY-MM-DDTHH:mm
      return new Date().toISOString().slice(0, 16)
    }
  },
  methods: {
    formatDate(dateStr) {
      if (!dateStr) return ''
      return new Date(dateStr).toLocaleDateString('es-ES')
    },
    async loadLoans(showAlert = true) {
      const email = this.memberEmail.trim()
      if (!email) {
        if (showAlert) {  // ← condición agregada
          alert('Por favor, ingresa un email')
        }
        return
      }
      // Validación básica (también condicional)
      if (!email.includes('@') || !email.includes('.')) {
        if (showAlert) {  // ← condición agregada
          alert('El email no tiene un formato válido')
        }
        return
      }
      this.isLoading = true
      try {
        const res = await api.getActiveLoansByEmail(email)
        this.loans = res.data
      } catch (err) {
        this.loans = []
        if (err.response && err.response.status === 404) {
          if (showAlert) {
            alert('No se encontró un socio con ese email')
          }
        } else {
          console.error('Error cargando préstamos:', err.message)
          if (showAlert) {
            alert('Error al cargar los préstamos')
          }
        }
      } finally {
        this.isLoading = false
      }
    },
    async createLoan() {
      try {
        await api.createLoan(this.newLoan)
        this.newLoan = { isbn: null, email: null }
        await this.loadLoans()
      } catch (err) {
        alert('Error al crear préstamo: ' + err.message)
      }
    },
    async returnLoan() {
      try {
        // Construir payload solo con return_date (si aplica)
        const payload = {}
        
        if (this.useCustomDate && this.customReturnDate) {
          const date = new Date(this.customReturnDate)
          const now = new Date()
          
          if (date > now) {
            alert('No se puede seleccionar una fecha futura')
            return
          }
          
          payload.return_date = date.toISOString()
        }
        
        // Enviar la petición: el ID va en la URL, el payload solo tiene return_date
        await api.returnLoan(this.returnLoanId, payload)
        
        // Resetear campos
        this.returnLoanId = null
        this.customReturnDate = ''
        this.useCustomDate = false
        
        // Recargar datos
        await this.loadLoans()
      } catch (err) {
        console.error('Error al devolver:', err)
        alert('Error al devolver: ' + (err.response?.data?.error || err.message))
      }
    }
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
.date-group {
  margin: 0.5rem 0;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-wrap: wrap;
}
.date-group label {
  display: flex;
  align-items: center;
  gap: 0.3rem;
}
</style>