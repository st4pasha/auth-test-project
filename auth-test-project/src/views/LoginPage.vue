<script setup>

import { ref } from 'vue'

import { useRouter } from 'vue-router'


const router = useRouter()


const urlRegister = 'http://localhost:8080/register'


const urlLogin = 'http://localhost:8080/login'


const registerUsername = ref('')


const registerPassword = ref('')


const loginUsername = ref('')


const loginPassword = ref('')


async function sendRequest(url, username, password) {


  try {


    const response = await fetch(url, {


      method: 'POST',


      headers: {


        'Content-Type': 'application/json'


      },


      body: JSON.stringify({


        "username": username,


        "password": password


      })


    })


    if (!response.ok) {

      throw new Error(`Ошибка сервера: ${response.status}`)


    }

    const token = await response.json()


    localStorage.setItem('token', token)

    await router.push('/account')

  } catch (error) {

    alert('Ошибка: ' + error.message)


  }


}


async function RegisterUser() {


  await sendRequest(


    urlRegister,


    registerUsername.value,


    registerPassword.value


  )


}


async function LoginUser() {


  if (!loginUsername.value || !loginPassword.value) {

    alert('Заполни все поля')

    return


  }


  await sendRequest(


    urlLogin,


    loginUsername.value,


    loginPassword.value


  )


}

function joinWithoutAcc() {
  localStorage.removeItem('token')
  router.push('/account')

}

</script>

<template>

  <main class="container">

    <h1>Авторизация</h1>

    <section>

      <h2>Вход в аккаунт</h2>

      <form @submit.prevent="LoginUser">

        <input


          type="text"


          v-model="loginUsername"


          placeholder="Введите логин"


        />

        <input


          type="password"


          v-model="loginPassword"


          placeholder="Введите пароль"


        />

        <button type="submit">


          Войти в аккаунт

        </button>

      </form>

    </section>

    <section>

      <h2>Регистрация</h2>



      <form @submit.prevent="RegisterUser">



        <input


          type="text"


          v-model="registerUsername"


          placeholder="Придумайте логин"


        />



        <input

type="password"

v-model="registerPassword"

placeholder="Придумайте пароль"

/>

<button type="submit">

Зарегистрироваться

</button>

</form>

</section>

<section>

<h2>Гостевой режим</h2>

<button @click="joinWithoutAcc">

Продолжить без аккаунта

</button>

</section>

</main>

</template>

<style scoped>

.container {

max-width: 500px;

margin: 50px auto;

padding: 20px;

}

section {

margin-bottom: 30px;

}

input {

display: block;

width: 100%;

padding: 12px;

margin: 10px 0;

box-sizing: border-box;

}

button {

padding: 12px 20px;

cursor: pointer;

}

</style>