<script setup lang="ts">
import { onMounted } from "vue";
import { useRouter } from "vue-router";
import { useAuthStore } from "../../stores/auth";

const auth = useAuthStore();
const router = useRouter();

onMounted(async () => {
    await auth.fetchUser();

    if (!auth.user) {
        await router.replace("/login");
        return;
    }

    await router.replace(
        auth.user.role === "admin"
            ? "/admin/dashboard"
            : "/nutritionist/dashboard"
    );
});
</script>

<template>
    <div class="callback">
        <p>Verifying your account...</p>
    </div>
</template>

<style scoped>
.callback {
    min-height: 100vh;
    display: grid;
    place-items: center;
}
</style>
