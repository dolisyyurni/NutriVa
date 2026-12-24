<script setup lang="ts">
import { ref } from "vue";
import { useRouter } from "vue-router";
import { useAuthStore } from "../../stores/auth";

const auth = useAuthStore();
const router = useRouter();

const fullName = ref("");
const email = ref("");
const phone = ref("");
const password = ref("");
const confirmPassword = ref("");

const error = ref("");
const success = ref("");
const loading = ref(false);

async function handleRegister() {
    error.value = "";
    success.value = "";

    if (password.value !== confirmPassword.value) {
        error.value = "Password tidak cocok";
        return;
    }

    if (password.value.length < 10) {
        error.value = "Password minimal 10 karakter";
        return;
    }

    loading.value = true;

    try {
        const result = await auth.register({
            full_name: fullName.value,
            email: email.value,
            password: password.value,
            phone: phone.value,
        });

        success.value = result.message;

        setTimeout(() => {
            router.push("/login");
        }, 2000);

    } catch (err: any) {
        error.value =
            err.response?.data?.message ??
            "Registrasi gagal";
    } finally {
        loading.value = false;
    }
}
</script>

<template>
    <div class="auth-container">
        <div class="auth-card">
            <h1>Create Account</h1>
            <p>Join NutriVa as a nutritionist</p>

            <form @submit.prevent="handleRegister">
                <label>Full Name</label>
                <input
                    v-model="fullName"
                    type="text"
                    autocomplete="name"
                    required
                />

                <label>Email</label>
                <input
                    v-model="email"
                    type="email"
                    autocomplete="email"
                    required
                />

                <label>Phone Number</label>
                <input
                    v-model="phone"
                    type="tel"
                    autocomplete="tel"
                />

                <label>Password</label>
                <input
                    v-model="password"
                    type="password"
                    autocomplete="new-password"
                    minlength="10"
                    required
                />

                <label>Confirm Password</label>
                <input
                    v-model="confirmPassword"
                    type="password"
                    autocomplete="new-password"
                    required
                />

                <p v-if="error" class="error">
                    {{ error }}
                </p>

                <p v-if="success" class="success">
                    {{ success }}
                </p>

                <button type="submit" :disabled="loading">
                    {{ loading ? "Creating..." : "Create Account" }}
                </button>
            </form>

            <p>
                Already have an account?
                <RouterLink to="/login">
                    Sign In
                </RouterLink>
            </p>
        </div>
    </div>
</template>

<style scoped>
.auth-container {
    min-height: 100vh;
    display: grid;
    place-items: center;
    background: #f5f7f6;
    padding: 24px;
}

.auth-card {
    width: 100%;
    max-width: 420px;
    background: white;
    padding: 36px;
    border-radius: 16px;
}

h1 { color: #176b55; }

label {
    display: block;
    margin-top: 16px;
    margin-bottom: 6px;
}

input {
    width: 100%;
    padding: 12px;
    border: 1px solid #ddd;
    border-radius: 8px;
    box-sizing: border-box;
}

button {
    width: 100%;
    margin-top: 20px;
    padding: 13px;
    background: #176b55;
    color: white;
    border: 0;
    border-radius: 8px;
    cursor: pointer;
}

.error { color: #dc2626; }
.success { color: #15803d; }
</style>
