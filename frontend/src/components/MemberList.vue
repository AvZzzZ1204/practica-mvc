<template>
  <div>
    <h2>👤 Socios</h2>
    <div class="grid">
      <div v-for="member in members" :key="member.ID" class="card">
        <h4>{{ member.name }}</h4>
        <p><strong>Email:</strong> {{ member.email }}</p>
        <p><strong>ID:</strong> {{ member.ID }}</p>
        <div class="actions">
          <button @click="openEditMember(member)" class="btn-edit">✏️ Editar</button>
          <button @click="deleteMember(member.ID)" class="btn-delete">🗑️ Eliminar</button>
        </div>
      </div>
    </div>

    <h3>➕ Añadir socio</h3>
    <form @submit.prevent="addMember">
      <input v-model="newMember.name" placeholder="Nombre" required />
      <input v-model="newMember.email" placeholder="Email" required />
      <button type="submit">Añadir</button>
    </form>

    <!-- Modal de edición -->
    <div v-if="editingMember" class="modal-overlay" @click.self="closeEditMember">
      <div class="modal">
        <h3>✏️ Editar socio</h3>
        <form @submit.prevent="updateMember">
          <input v-model="editMemberData.name" placeholder="Nombre" required />
          <input v-model="editMemberData.email" placeholder="Email" required />
          <div class="modal-actions">
            <button type="submit">Guardar</button>
            <button type="button" @click="closeEditMember">Cancelar</button>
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
      members: [],
      newMember: { name: '', email: '' },
      editingMember: false,
      editMemberData: { ID: null, name: '', email: '' },
    }
  },
  mounted() {
    this.loadMembers()
  },
  methods: {
    async loadMembers() {
      try {
        const res = await api.getMembers()
        this.members = res.data
      } catch (err) {
        alert('Error cargando socios: ' + err.message)
      }
    },
    async addMember() {
      try {
        await api.createMember(this.newMember)
        this.newMember = { name: '', email: '' }
        await this.loadMembers()
      } catch (err) {
        alert('Error al añadir socio: ' + err.message)
      }
    },
    openEditMember(member) {
      this.editingMember = true
      this.editMemberData = { ...member }
    },
    closeEditMember() {
      this.editingMember = false
      this.editMemberData = { ID: null, name: '', email: '' }
    },
    async updateMember() {
      try {
        await api.updateMember(this.editMemberData.ID, this.editMemberData)
        this.closeEditMember()
        await this.loadMembers()
      } catch (err) {
        alert('Error al actualizar: ' + err.message)
      }
    },
    async deleteMember(id) {
      if (!confirm('¿Estás seguro de eliminar este socio?')) return
      try {
        await api.deleteMember(id)
        await this.loadMembers()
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