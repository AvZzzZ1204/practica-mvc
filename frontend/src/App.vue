<template>
  <div id="app">
    <header>
      <h1>📚 Alejandría</h1>
      <nav>
        <router-link to="/">Libros</router-link>
        <router-link to="/members">Socios</router-link>
        <router-link to="/loans">Préstamos</router-link>
      </nav>
    </header>
    <main>
      <router-view />
    </main>
  </div>
</template>

<script>
export default {
  name: 'App',
}
</script>

<style scoped>
header {
  background: #1a1a2e;
  color: white;
  padding: 1rem 2rem;
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
}
nav a {
  color: white;
  margin-left: 1.5rem;
  text-decoration: none;
}
nav a.router-link-active {
  color: #f0c27f;
  font-weight: bold;
}
main {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 2rem;
}
</style>