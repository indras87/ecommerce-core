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

  const field = "mt-1 block w-full rounded border border-line px-2 py-2 text-sm";
</script>

<form class="panel grid max-w-xl gap-4 p-6 sm:grid-cols-2" onsubmit={save}>
  <label class="field-label">Nama depan<input bind:value={firstName} class={field} />{#if errors.firstName}<span class="field-error">{errors.firstName}</span>{/if}</label>
  <label class="field-label">Nama belakang<input bind:value={lastName} class={field} />{#if errors.lastName}<span class="field-error">{errors.lastName}</span>{/if}</label>
  <label class="field-label">Username<input bind:value={username} autocomplete="off" class={field} />{#if errors.username}<span class="field-error">{errors.username}</span>{/if}</label>
  <label class="field-label">Email<input type="email" bind:value={email} autocomplete="off" class={field} />{#if errors.email}<span class="field-error">{errors.email}</span>{/if}</label>
  <label class="field-label sm:col-span-2">Password<input type="password" bind:value={password} autocomplete="new-password" class={field} />{#if errors.password}<span class="field-error">{errors.password}</span>{/if}</label>
  <div class="sm:col-span-2">
    <button type="submit" disabled={loading} class="btn-primary">{loading ? "Menyimpan…" : "Buat user"}</button>
    <a href="/users" class="ml-3 text-sm link">Batal</a>
    {#if message}<p class="mt-2 text-sm text-bad" role="alert">{message}</p>{/if}
  </div>
</form>
