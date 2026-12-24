import axios from "axios";

const api = axios.create({
    baseURL: "http://localhost:8080/api",
    withCredentials: true,
    headers: {
        "Content-Type": "application/json",
    },
});

export interface User {
    id: string;
    full_name: string;
    email: string;
    role: "admin" | "nutritionist";
}

export const authService = {
    async register(data: {
        full_name: string;
        email: string;
        password: string;
        phone?: string;
    }) {
        const response = await api.post(
            "/auth/register",
            data
        );

        return response.data;
    },

    async login(data: {
        email: string;
        password: string;
    }) {
        const response = await api.post(
            "/auth/login",
            data
        );

        return response.data;
    },

    async getMe(): Promise<{ user: User }> {
        const response = await api.get("/auth/me");
        return response.data;
    },

    async logout() {
        return api.post("/auth/logout");
    },

    googleLogin() {
        window.location.href =
            "http://localhost:8080/api/auth/google";
    },
};

export default api;
