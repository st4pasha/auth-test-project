<script setup>
import { ref } from 'vue';

 

const urlPrivate = "http://localhost:8080/private"
const message = ref('')

async function privateFunc() {
    const response = await fetch(urlPrivate)
    message.value = await response.json()
}

</script>



<template> 
    <div> <button @click="privateFunc"> Приватная кнопка только с токеном </button></div>
    <p> {{ message }}</p>
</template>