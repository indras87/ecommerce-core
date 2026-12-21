<script lang="ts">
  import { ApiError } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { validateUser } from "../lib/userForm";

  let firstName = $state("");
  let lastName = $state("");
  let username = $state("");
  let email = $state("");
  let password = $state("");
  let errors = $state<Record<string, string>>({});
  let message = $state("");
  let loading = $state(false);

  async function save(e: Event) {
    e.preventDefault();
    if (loading) return;
    errors = validateUser({ firstName, lastName, username, email, password });
    message = "";
    if (Object.keys(errors).length) return;
    loading = true;
    try {
      await clientApi("/api/admin/users", {
        body: { firstName: firstName.trim(), lastName: lastName.trim(), username: username.trim(), emailAddress: [email.trim()], password },
      });
      window.location.href = "/users";
      return;
    } catch (err) {
      message = err instanceof ApiError ? err.message : "Gagal membuat user. Coba lagi nanti.";
    }
    loading = false;
  }

  const field = "mt-1 block w-full rounded border border-slate-300 px-2 py-2 text-sm";
</script>

<form class="grid max-w-xl gap-4 sm:grid-cols-2" onsubmit={save}>
  <label class="text-sm">Nama depan<input bind:value={firstName} class={field} />{#if errors.firstName}<span class="text-xs text-red-600">{errors.firstName}</span>{/if}</label>
  <label class="text-sm">Nama belakang<input bind:value={lastName} class={field} />{#if errors.lastName}<span class="text-xs text-red-600">{errors.lastName}</span>{/if}</label>
  <label class="text-sm">Username<input bind:value={username} autocomplete="off" class={field} />{#if errors.username}<span class="text-xs text-red-600">{errors.username}</span>{/if}</label>
  <label class="text-sm">Email<input type="email" bind:value={email} autocomplete="off" class={field} />{#if errors.email}<span class="text-xs text-red-600">{errors.email}</span>{/if}</label>
  <label class="text-sm sm:col-span-2">Password<input type="password" bind:value={password} autocomplete="new-password" class={field} />{#if errors.password}<span class="text-xs text-red-600">{errors.password}</span>{/if}</label>
  <div class="sm:col-span-2">
    <button type="submit" disabled={loading} class="rounded bg-slate-900 px-5 py-2 text-sm text-white disabled:opacity-50">{loading ? "Menyimpan…" : "Buat user"}</button>
    <a href="/users" class="ml-3 text-sm underline">Batal</a>
    {#if message}<p class="mt-2 text-sm text-red-600" role="alert">{message}</p>{/if}
  </div>
</form>
