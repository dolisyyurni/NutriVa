<script setup lang="ts">
import { ref } from "vue";
import { useRouter } from "vue-router";
import { useAuthStore } from "../../stores/auth";
import { authService } from "../../services/auth";

const router = useRouter();
const auth = useAuthStore();

const email = ref("");
const password = ref("");
const error = ref("");
const success = ref("");
const loading = ref(false);

async function handleLogin() {
    error.value = "";
    success.value = "";
    loading.value = true;

    try {
        await auth.login(email.value, password.value);

        const destination =
            auth.user?.role === "admin"
                ? "/admin/dashboard"
                : "/nutritionist/dashboard";

        await router.push(destination);
    } catch (err: any) {
        error.value =
            err.response?.data?.message ??
            "Login gagal. Periksa koneksi dan kredensial.";
    } finally {
        loading.value = false;
    }
}

function handleGoogleLogin() {
    authService.googleLogin();
}
</script>

<template>
    <div class="auth-container">
        <div class="auth-card">
            <h1>Welcome to NutriVa</h1>
            <p>Sign in to your account</p>

            <p v-if="$route.query.status === 'pending'" class="success">
                Akun Google berhasil didaftarkan.
                Silakan tunggu persetujuan admin.
            </p>

            <form @submit.prevent="handleLogin">
                <label>Email</label>
                <input
                    v-model="email"
                    type="email"
                    placeholder="Enter your email"
                    autocomplete="email"
                    required
                />

                <label>Password</label>
                <input
                    v-model="password"
                    type="password"
                    placeholder="Enter your password"
                    autocomplete="current-password"
                    required
                />

                <p v-if="error" class="error">
                    {{ error }}
                </p>

                <button type="submit" :disabled="loading">
                    {{ loading ? "Signing in..." : "Sign In" }}
                </button>
            </form>

            <div class="divider">OR</div>

            <button
                type="button"
                class="google-button"
                @click="handleGoogleLogin"
            >
                Continue with Google
            </button>

            <p>
                Don't have an account?
                <RouterLink to="/register">
                    Sign Up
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
    box-shadow: 0 8px 30px rgba(0,0,0,.06);
}

h1 { color: #176b55; }

label {
    display: block;
    margin-top: 18px;
    margin-bottom: 8px;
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
    padding: 13px;
    margin-top: 20px;
    border: 0;
    border-radius: 8px;
    background: #176b55;
    color: white;
    cursor: pointer;
}

button:disabled {
    opacity: .6;
    cursor: not-allowed;
}

.google-button {
    background: white;
    color: #333;
    border: 1px solid #ddd;
}

.divider {
    text-align: center;
    margin: 20px;
    color: #999;
}

.error { color: #dc2626; }
.success { color: #15803d; }
</style>
