import { defineStore } from "pinia";
import { ref } from "vue";
import {
    authService,
    type User
} from "../services/auth";

export const useAuthStore = defineStore("auth", () => {
    const user = ref<User | null>(null);
    const loading = ref(false);
    const initialized = ref(false);

    async function login(
        email: string,
        password: string
    ) {
        loading.value = true;

        try {
            await authService.login({
                email,
                password,
            });

            await fetchUser();
        } finally {
            loading.value = false;
        }
    }

    async function register(data: {
        full_name: string;
        email: string;
        password: string;
        phone?: string;
    }) {
        loading.value = true;

        try {
            return await authService.register(data);
        } finally {
            loading.value = false;
        }
    }

    async function fetchUser() {
        try {
            const response = await authService.getMe();
            user.value = response.user;
        } catch {
            user.value = null;
        } finally {
            initialized.value = true;
        }
    }

    async function logout() {
        try {
            await authService.logout();
        } finally {
            user.value = null;
        }
    }

    return {
        user,
        loading,
        initialized,
        login,
        register,
        fetchUser,
        logout,
    };
});
