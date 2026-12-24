import {
    createRouter,
    createWebHistory
} from "vue-router";

import { useAuthStore } from "../stores/auth";

import Login from "../views/auth/Login.vue";
import Register from "../views/auth/Register.vue";
import AuthCallback from "../views/auth/AuthCallback.vue";

const router = createRouter({
    history: createWebHistory(),

    routes: [
        {
            path: "/login",
            component: Login,
        },
        {
            path: "/register",
            component: Register,
        },
        {
            path: "/auth/callback",
            component: AuthCallback,
        },
        {
            path: "/admin/dashboard",
            component: () => import(
                "../views/admin/Dashboard.vue"
            ),
            meta: {
                requiresAuth: true,
                role: "admin",
            },
        },
        {
            path: "/nutritionist/dashboard",
            component: () => import(
                "../views/nutritionist/Dashboard.vue"
            ),
            meta: {
                requiresAuth: true,
                role: "nutritionist",
            },
        },
    ],
});

router.beforeEach(async (to) => {
    const auth = useAuthStore();

    if (!auth.initialized) {
        await auth.fetchUser();
    }

    if (to.meta.requiresAuth && !auth.user) {
        return "/login";
    }

    if (
        to.meta.role &&
        auth.user?.role !== to.meta.role
    ) {
        return auth.user?.role === "admin"
            ? "/admin/dashboard"
            : "/nutritionist/dashboard";
    }

    if (
        (to.path === "/login" || to.path === "/register") &&
        auth.user
    ) {
        return auth.user.role === "admin"
            ? "/admin/dashboard"
            : "/nutritionist/dashboard";
    }

    return true;
});

export default router;
