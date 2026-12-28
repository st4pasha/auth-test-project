<script setup>
import { ref } from 'vue';
import {useRouter} from 'vue-router';

const router = useRouter()

const urlRegister = "http://localhost:8080/register"
const urlLogin = "http://localhost:8080/login"

let registerPassword = ref('')
let registerUsername = ref('')
let createdUser = ref(null)

let loginUsername = ref('')
let loginPassword = ref('')

async function RegisterUser() {

  try {
    const response = await fetch(urlRegister, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({
      "username": registerUsername.value,
      "password": registerPassword.value
    })
  })

  if (!response.ok) {
    throw new Error('Error with server, code - ' + response.status);
  }

  const data = await response.json()

  createdUser.value = data

  registerUsername.value = ''
  registerPassword.value = ''

  alert("Регистация прошла успешно")

  localStorage.setItem('token', data.token)

  router.push('/account')

  } catch (e) {
    alert("Произошла ошибка, " + e.message)
  }

}

async function LoginUser() {

  try {
    const response = await fetch(urlLogin, {
    method: 'POST', 
    headers: {
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({
      "username": loginUsername.value,
      "password": loginPassword.value
    })
  })

  if (!response.ok) {
    throw new Error("Errow with server, code - " + response.status)
  }

  loginUsername.value = ''
  loginPassword.value = ''

  const data = await response.json()

  alert("Авторизация прошла успешно")

  localStorage.setItem('token', data.token)

  router.push('/account')

  } catch(e) {
    alert("Произошла ошибка, " + e.message)
  }

}

function joinWithoutAcc() {
  router.push('/account')
}

</script>

<template>
  <header class="header">
    <h1 style="font-size: 50px;"> Авторизация </h1>
  </header>


  <div> 
    <h2> Авторизация </h2>
    <input type="text" v-model="loginUsername" placeholder="Введите логин"> Имя пользователя
    <input type="password" v-model="loginPassword" placeholder="Введите пароль"> Пароль пользователя
    <button @click="LoginUser"> Войти в аккаунт </button>

   </div>


   <div> 
    <h2> Регистрация</h2>
    <input type="text" v-model="registerUsername" placeholder="Введите логин"> Придумайте имя пользователя
    <input type="password" v-model="registerPassword" placeholder="Введите пароль"> Придумайте пароль для пользователя
    <button @click="RegisterUser"> Зарегистрироваться</button>

    <p> {{ createdUser }}</p>
   </div>


   <div> <button @click="joinWithoutAcc"> Продолжить без аккаунта </button></div>


</template>



<style scoped>
header {
  line-height: 1.5;
}

.logo {
  display: block;
  margin: 0 auto 2rem;
}

@media (min-width: 1024px) {
  header {
    display: flex;
    place-items: center;
    padding-right: calc(var(--section-gap) / 2);
  }

  .logo {
    margin: 0 2rem 0 0;
  }

  header .wrapper {
    display: flex;
    place-items: flex-start;
    flex-wrap: wrap;
  }
}
</style>
