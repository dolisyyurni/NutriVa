<script setup lang="ts">
import { computed, ref } from 'vue'

type Mode = 'login' | 'signup'

const mode = ref<Mode>('signup')
const fullName = ref('')
const email = ref('')
const password = ref('')
const showPassword = ref(false)
const loading = ref(false)
const message = ref('')
const error = ref(false)
const submitted = ref(false)
const isSignup = computed(() => mode.value === 'signup')

function switchMode(next: Mode) {
  mode.value = next
  message.value = ''
  submitted.value = false
}

async function submitForm() {
  submitted.value = true
  message.value = ''
  if (isSignup.value && !fullName.value.trim()) return
  if (!email.value.trim() || password.value.length < 8) return

  loading.value = true
  error.value = false
  try {
    const response = await fetch(`${import.meta.env.VITE_API_URL || 'http://localhost:8080'}/api/auth/${mode.value}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ full_name: fullName.value.trim(), email: email.value.trim(), password: password.value }),
    })
    const data = await response.json()
    if (!response.ok) throw new Error(data.message || 'Something went wrong. Please try again.')
    localStorage.setItem('nutriva_token', data.token)
    localStorage.setItem('nutriva_user', JSON.stringify(data.user))
    message.value = isSignup.value ? 'Your account is ready. Welcome to NutriVa!' : `Welcome back, ${data.user.full_name}!`
  } catch (cause) {
    error.value = true
    message.value = cause instanceof TypeError ? 'Unable to connect to the server. Please check that the Go backend is running.' : cause instanceof Error ? cause.message : 'Something went wrong. Please try again.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <main class="auth-shell">
    <section class="visual-panel" aria-label="About NutriVa">
      <div class="visual-grain"></div>
      <header class="brand"><span class="brand-mark"><svg viewBox="0 0 32 32" fill="none" aria-hidden="true"><path d="M16 27V14m0 5c-7 0-11-4-11-11 7 0 11 4 11 11Zm0-3c0-7 4-11 11-11 0 7-4 11-11 11Z" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"/></svg></span><span>nutriva<span class="brand-dot">.</span></span></header>
      <div class="visual-copy"><span class="eyebrow"><span class="eyebrow-dot"></span> YOUR WELLNESS, REIMAGINED</span><h1>Feel better.<br>Live <em>healthier.</em><br>Every day.</h1><p>Start your journey to a more balanced life with nutrition that understands what you need.</p><div class="social-proof"><div class="avatar-stack"><span>R</span><span>A</span><span>D</span><span>+</span></div><div><strong>12,000+</strong><small>people choosing a healthier life</small></div><span class="proof-divider"></span><div class="rating"><span>★★★★★</span><small>4.9/5 rating</small></div></div></div>
      <div class="visual-bottom"><span>01 — PERSONALIZED NUTRITION</span><span>JAKARTA, INDONESIA <i>↗</i></span></div>
      <div class="decor decor-one"></div><div class="decor decor-two"></div>
    </section>

    <section class="form-panel">
      <div class="mobile-brand"><span class="brand-mark"><svg viewBox="0 0 32 32" fill="none" aria-hidden="true"><path d="M16 27V14m0 5c-7 0-11-4-11-11 7 0 11 4 11 11Zm0-3c0-7 4-11 11-11 0 7-4 11-11 11Z" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"/></svg></span><span>nutriva<span class="brand-dot">.</span></span></div>
      <div class="form-wrap">
        <div class="form-heading"><span class="step-label">{{ isSignup ? 'START YOUR JOURNEY' : 'GOOD TO HAVE YOU BACK' }}</span><h2>{{ isSignup ? 'Meet your healthiest self.' : 'Welcome back.' }}</h2><p>{{ isSignup ? 'Create an account and find your balance.' : 'Sign in to continue your wellness journey.' }}</p></div>
        <div class="mode-switch" role="tablist" aria-label="Choose account type"><button :class="{ active: isSignup }" role="tab" :aria-selected="isSignup" @click="switchMode('signup')">Create account</button><button :class="{ active: !isSignup }" role="tab" :aria-selected="!isSignup" @click="switchMode('login')">Sign in</button></div>
        <form class="auth-form" @submit.prevent="submitForm" novalidate>
          <label v-if="isSignup" class="field"><span>Full name</span><div class="input-wrap"><svg viewBox="0 0 24 24" fill="none" aria-hidden="true"><circle cx="12" cy="8" r="3.5"/><path d="M5 20c.6-3.3 3.3-5.5 7-5.5s6.4 2.2 7 5.5"/></svg><input v-model="fullName" autocomplete="name" placeholder="What should we call you?" required><span v-if="submitted && !fullName.trim()" class="field-error">Please enter your full name.</span></div></label>
          <label class="field"><span>Email address</span><div class="input-wrap"><svg viewBox="0 0 24 24" fill="none" aria-hidden="true"><rect x="3.5" y="5" width="17" height="14" rx="3"/><path d="m5 7 7 5.5L19 7"/></svg><input v-model="email" type="email" autocomplete="email" placeholder="name@email.com" required></div><small v-if="submitted && !email.trim()" class="field-error">Please enter your email address.</small></label>
          <label class="field"><span>Password</span><div class="input-wrap"><svg viewBox="0 0 24 24" fill="none" aria-hidden="true"><rect x="4.5" y="10" width="15" height="11" rx="2.5"/><path d="M8 10V7a4 4 0 0 1 8 0v3m-4 5v2"/></svg><input v-model="password" :type="showPassword ? 'text' : 'password'" :autocomplete="isSignup ? 'new-password' : 'current-password'" placeholder="At least 8 characters" required minlength="8"><button class="reveal" type="button" :aria-label="showPassword ? 'Hide password' : 'Show password'" @click="showPassword = !showPassword"><svg viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M2.8 12s3.2-6 9.2-6 9.2 6 9.2 6-3.2 6-9.2 6-9.2-6-9.2-6Z"/><circle cx="12" cy="12" r="2.5"/></svg></button></div><small v-if="submitted && password.length < 8" class="field-error">Password must be at least 8 characters.</small></label>
          <div v-if="!isSignup" class="form-options"><label class="remember"><input type="checkbox"><span class="checkmark"></span> Remember me</label><a href="#help">Forgot password?</a></div>
          <button class="submit-button" type="submit" :disabled="loading">{{ loading ? 'Please wait…' : isSignup ? 'Create your free account' : 'Sign in to your account' }}<svg viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M5 12h14m-6-6 6 6-6 6"/></svg></button>
          <p v-if="message" class="status-message" :class="{ error }" role="status">{{ message }}</p>
        </form>
        <div class="separator"><span></span><small>or continue with</small><span></span></div>
        <button class="google-button" type="button" @click="message = 'Google sign-in is coming soon.'"><svg viewBox="0 0 24 24" aria-hidden="true"><path fill="#4285F4" d="M21.6 12.23c0-.71-.06-1.39-.18-2.05H12v3.88h5.38a4.6 4.6 0 0 1-2 3.02v2.52h3.24c1.9-1.75 2.98-4.33 2.98-7.37Z"/><path fill="#34A853" d="M12 22c2.7 0 4.97-.9 6.62-2.4l-3.24-2.52c-.9.6-2.04.96-3.38.96-2.6 0-4.8-1.76-5.6-4.12H3.05v2.6A10 10 0 0 0 12 22Z"/><path fill="#FBBC05" d="M6.4 13.92a6 6 0 0 1 0-3.84v-2.6H3.05a10 10 0 0 0 0 9.04l3.35-2.6Z"/><path fill="#EA4335" d="M12 5.96c1.47 0 2.79.5 3.82 1.5l2.87-2.87C16.96 2.95 14.7 2 12 2a10 10 0 0 0-8.95 5.48l3.35 2.6c.8-2.36 3-4.12 5.6-4.12Z"/></svg>Continue with Google</button>
        <p class="legal">By continuing, you agree to our <a href="#terms">Terms &amp; Conditions</a> and <a href="#privacy">Privacy Policy</a>.</p>
      </div>
      <footer class="form-footer"><span>© 2026 NutriVa Health</span><a href="#help">Need help? <strong>Contact us</strong></a></footer>
    </section>
  </main>
</template>

<style>
@import url('https://fonts.googleapis.com/css2?family=DM+Sans:wght@400;500;600;700&family=Manrope:wght@400;500;600;700;800&display=swap');
:root{font-family:'DM Sans',sans-serif;color:#20251e;background:#fff;font-synthesis:none;text-rendering:optimizeLegibility;-webkit-font-smoothing:antialiased;-moz-osx-font-smoothing:grayscale;font-optical-sizing:auto;font-weight:400}*{box-sizing:border-box}body{margin:0;min-width:360px;min-height:100vh}button,input{font:inherit}.auth-shell{min-height:100vh;display:grid;grid-template-columns:minmax(420px,1fr) minmax(520px,1fr);background:#fff}.visual-panel{position:relative;overflow:hidden;display:flex;flex-direction:column;justify-content:space-between;min-height:100vh;padding:48px clamp(38px,6.6vw,102px) 32px;background:radial-gradient(ellipse at 14% 88%,rgba(205,229,183,.56),transparent 38%),linear-gradient(145deg,#eef4e6 2%,#e6eddb 56%,#e1ebd8 100%)}.visual-grain{position:absolute;inset:0;opacity:.17;pointer-events:none;background-image:url("data:image/svg+xml,%3Csvg viewBox='0 0 180 180' xmlns='http://www.w3.org/2000/svg'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='.85' numOctaves='3' stitchTiles='stitch'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)' opacity='.16'/%3E%3C/svg%3E")}.brand,.mobile-brand{position:relative;z-index:1;display:flex;align-items:center;gap:11px;font-family:Manrope,sans-serif;font-size:24px;font-weight:800;letter-spacing:-1.3px;color:#203824}.brand-mark{width:37px;height:37px;display:grid;place-items:center;background:#28442f;color:#f3f5e9;border-radius:12px}.brand-mark svg{width:27px;height:27px}.brand-dot{color:#79a559}.visual-copy{position:relative;z-index:1;margin-top:-13px;max-width:510px}.eyebrow,.step-label{font-size:10px;letter-spacing:1.7px;font-weight:700;color:#627259}.eyebrow{display:inline-flex;align-items:center;gap:9px}.eyebrow-dot{height:7px;width:7px;border-radius:50%;background:#7e9e60;box-shadow:0 0 0 4px rgba(126,158,96,.13)}.visual-copy h1{font-family:Manrope,sans-serif;font-size:clamp(48px,5.3vw,76px);line-height:1.11;letter-spacing:-4.9px;color:#233628;margin:26px 0 18px;font-weight:600}.visual-copy h1 em{font-family:Georgia,serif;font-weight:400;color:#688d50;letter-spacing:-4.2px}.visual-copy>p{font-size:15px;line-height:1.8;color:#687563;max-width:385px;margin:0}.social-proof{margin-top:41px;padding-top:23px;border-top:1px solid rgba(79,99,68,.16);display:flex;align-items:center;gap:13px}.avatar-stack{display:flex;padding-left:2px}.avatar-stack span{height:31px;width:31px;border-radius:50%;display:grid;place-items:center;margin-left:-3px;border:2px solid #e9efdf;background:#d1a48d;color:#fff;font-size:10px;font-weight:700}.avatar-stack span:nth-child(2){background:#778a69}.avatar-stack span:nth-child(3){background:#c3a26f}.avatar-stack span:nth-child(4){background:#edf2e7;color:#627259}.social-proof strong,.rating small{display:block;font-size:11px;color:#324334}.social-proof small{display:block;color:#828b7d;font-size:9px;margin-top:3px}.proof-divider{height:30px;width:1px;background:#d4ddcb;margin:0 7px}.rating>span{font-size:11px;color:#9aab63;letter-spacing:1px}.visual-bottom{position:relative;z-index:1;display:flex;justify-content:space-between;font-size:8px;font-weight:700;letter-spacing:1.2px;color:#87917e}.visual-bottom i{font-style:normal;margin-left:4px;color:#62804e}.decor{position:absolute;pointer-events:none;border:1px solid rgba(98,128,78,.12);border-radius:50%}.decor-one{height:450px;width:450px;right:-300px;top:14%}.decor-two{height:570px;width:570px;right:-360px;top:8%}.form-panel{min-height:100vh;display:flex;flex-direction:column;align-items:center;padding:48px clamp(40px,7.3vw,112px) 22px}.mobile-brand{display:none}.form-wrap{width:100%;max-width:390px;margin:auto 0}.form-heading .step-label{color:#829276}.form-heading h2{font-family:Manrope,sans-serif;font-size:29px;letter-spacing:-1.15px;line-height:1.25;margin:13px 0 8px;color:#252b23}.form-heading>p{font-size:13px;color:#858a82;margin:0 0 26px}.mode-switch{display:grid;grid-template-columns:1fr 1fr;background:#f4f5f1;padding:4px;border-radius:9px;margin-bottom:23px}.mode-switch button{height:38px;border:0;background:transparent;border-radius:6px;font-size:12px;color:#777d73;cursor:pointer}.mode-switch button.active{background:white;color:#304b31;font-weight:700;box-shadow:0 1px 4px rgba(32,41,28,.1)}.auth-form{display:flex;flex-direction:column;gap:16px}.field{display:flex;flex-direction:column;gap:7px;font-size:11px;font-weight:600;color:#40463d}.input-wrap{height:45px;display:flex;align-items:center;gap:11px;border:1px solid #e5e8e1;border-radius:7px;padding:0 12px;transition:border-color .2s,box-shadow .2s}.input-wrap:focus-within{border-color:#779362;box-shadow:0 0 0 3px rgba(119,147,98,.1)}.input-wrap>svg,.reveal svg{height:17px;width:17px;stroke:#8f978a;stroke-width:1.55;stroke-linecap:round;stroke-linejoin:round;flex:none}.input-wrap input{border:0;outline:none;min-width:0;width:100%;height:100%;background:transparent;color:#30362e;font-size:12px}.input-wrap input::placeholder{color:#b2b6ae}.reveal{display:grid;place-items:center;border:0;background:none;cursor:pointer;padding:3px}.field-error{color:#ba4b42;font-size:10px;font-weight:500}.form-options{display:flex;justify-content:space-between;align-items:center;margin-top:-2px;font-size:10px}.form-options>a,.legal a,.form-footer a strong{color:#587748;text-decoration:none;font-weight:600}.remember{display:flex;align-items:center;gap:7px;color:#70776d;cursor:pointer}.remember input{position:absolute;opacity:0}.checkmark{height:14px;width:14px;border:1px solid #d7dcd2;border-radius:3px;position:relative}.remember input:checked+.checkmark{background:#45633f;border-color:#45633f}.remember input:checked+.checkmark:after{content:'✓';position:absolute;color:white;font-size:10px;left:2px;top:-1px}.submit-button{height:46px;margin-top:2px;width:100%;border:0;border-radius:7px;background:#324d34;color:white;display:flex;align-items:center;justify-content:center;gap:9px;font-size:12px;font-weight:700;cursor:pointer;box-shadow:0 4px 9px rgba(40,66,42,.12);transition:background .2s,transform .2s}.submit-button:hover{background:#263f28;transform:translateY(-1px)}.submit-button:disabled{opacity:.65;cursor:wait}.submit-button svg{height:16px;width:16px;stroke:currentColor;stroke-width:1.8;stroke-linecap:round;stroke-linejoin:round}.status-message{margin:-5px 0 0;padding:10px 12px;border-radius:6px;background:#edf4e9;color:#44633c;font-size:11px;line-height:1.5}.status-message.error{background:#fbefed;color:#a74439}.separator{display:flex;align-items:center;gap:12px;margin:20px 0 16px}.separator span{height:1px;flex:1;background:#eceee9}.separator small{font-size:10px;color:#a1a69e;white-space:nowrap}.google-button{height:44px;width:100%;border:1px solid #e6e8e3;border-radius:7px;background:white;display:flex;align-items:center;justify-content:center;gap:9px;color:#51574f;font-size:11px;font-weight:600;cursor:pointer;transition:background .2s}.google-button:hover{background:#fafbf9}.google-button svg{height:16px;width:16px}.legal{font-size:9px;text-align:center;line-height:1.75;color:#9a9f97;margin:17px 5px 0}.form-footer{width:100%;max-width:390px;display:flex;justify-content:space-between;color:#a2a69f;font-size:9px}.form-footer a{color:#8b9188;text-decoration:none}.form-footer a strong{font-weight:600}
@media(max-width:900px){.auth-shell{grid-template-columns:minmax(340px,.85fr) minmax(430px,1.15fr)}.visual-panel{padding-left:38px;padding-right:35px}.visual-copy h1{font-size:56px;letter-spacing:-3.6px}.form-panel{padding-left:48px;padding-right:48px}}
@media(max-width:680px){body{min-width:360px}.auth-shell{display:block}.visual-panel{display:none}.form-panel{min-height:100vh;padding:24px 25px 20px}.mobile-brand{display:flex;align-self:flex-start;font-size:21px}.mobile-brand .brand-mark{width:33px;height:33px;border-radius:10px}.mobile-brand .brand-mark svg{width:24px;height:24px}.form-wrap{max-width:420px;margin:auto 0;padding:30px 0 35px}.form-heading h2{font-size:27px}.form-footer{max-width:420px;font-size:9px}.legal{max-width:330px;margin-left:auto;margin-right:auto}}
@media(max-height:720px) and (min-width:681px){.visual-panel,.form-panel{padding-top:28px;padding-bottom:20px}.form-wrap{margin:20px 0}.form-heading>p{margin-bottom:18px}.auth-form{gap:12px}.separator{margin:14px 0 12px}.legal{margin-top:12px}.social-proof{margin-top:25px}}
</style>
