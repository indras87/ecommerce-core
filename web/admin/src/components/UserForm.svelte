<script lang="ts">
  import { ApiError } from "@core/shared";
  import { clientApi } from "../lib/api";
  import { revealError } from "../lib/revealError";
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
    if (Object.keys(errors).length) return revealError();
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
    revealError();
  }

</script>

<form id="form-user" class="kolom" onsubmit={save}>
  <section class="panel isi kolom-utama">
    <h2 class="judul">Data akun</h2>
    <div class="mt-4 grid gap-4 md:grid-cols-2 md:gap-5">
      <label class="field-label">Nama depan<input bind:value={firstName} class="field" />{#if errors.firstName}<span class="field-error block">{errors.firstName}</span>{/if}</label>
      <label class="field-label">Nama belakang<input bind:value={lastName} class="field" />{#if errors.lastName}<span class="field-error block">{errors.lastName}</span>{/if}</label>
      <label class="field-label">Username<input bind:value={username} autocomplete="off" class="field" />{#if errors.username}<span class="field-error block">{errors.username}</span>{/if}</label>
      <label class="field-label">Email<input type="email" bind:value={email} autocomplete="off" class="field" />{#if errors.email}<span class="field-error block">{errors.email}</span>{/if}</label>
      <label class="field-label md:col-span-2">Password<input type="password" bind:value={password} autocomplete="new-password" class="field" />{#if errors.password}<span class="field-error block">{errors.password}</span>{/if}</label>
    </div>
    {#if message}<p class="alert-error mt-4" role="alert">{message}</p>{/if}
  </section>
  <section class="kaca isi kolom-riwayat">
    <h2 class="judul">Peran</h2>
    <p class="muted mt-2">User baru dibuat sebagai pelanggan dan langsung bisa masuk dengan password ini.</p>
  </section>
  <button type="submit" disabled={loading} class="btn-accent w-full lg:hidden">{loading ? "Menyimpan…" : "Buat user"}</button>
</form>
