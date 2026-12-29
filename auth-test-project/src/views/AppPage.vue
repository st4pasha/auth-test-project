<script setup>

import { ref } from 'vue'

const urlPrivate = 'http://localhost:8080/private'

const token = localStorage.getItem('token')

const message = ref('')

async function privateFunc() {



  if (!token) {


    message.value = 'Ты не можешь использовать эту кнопку без аккауньа'

    return


  }


  try {

    const response = await fetch(urlPrivate, {


      method: 'GET',


      headers: {


        Authorization: `Bearer ${token}`


      }


    })

    if (!response.ok) {


      message.value = 'Не удалось получить доступ'

      return


    }


    message.value = await response.text()

  } catch (error) {


    message.value = 'Ошибка соединения с сервером'


  }


}

</script>

<template>


  <div>

    <h1>Главная страница</h1>

    <button @click="privateFunc">


      Приватная кнопка только с токеном

    </button>

    <p>{{ message }}</p>

  </div>

</template>