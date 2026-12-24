/** Dialog konfirmasi bergaya admin, pengganti window.confirm. Mengembalikan true bila pengguna menyetujui. */
export function confirmDialog({ title, text = "", action = "Hapus" }: { title: string; text?: string; action?: string }): Promise<boolean> {
  const dialog = document.createElement("dialog");
  dialog.className = "dialog";
  const id = `konfirmasi-${Date.now()}`;
  dialog.setAttribute("aria-labelledby", id);

  const add = <K extends keyof HTMLElementTagNameMap>(parent: HTMLElement, tag: K, className: string, content = "") => {
    const el = document.createElement(tag);
    el.className = className;
    el.textContent = content; // textContent: nama produk atau email tidak pernah dibaca sebagai HTML
    parent.append(el);
    return el;
  };
  add(dialog, "h2", "text-[1.375rem] font-extrabold", title).id = id;
  if (text) add(dialog, "p", "mt-2 text-mist", text);
  const form = add(dialog, "form", "mt-6 flex gap-2.5");
  form.method = "dialog";
  // Tombol batal lebih dulu supaya mendapat fokus awal; Enter tidak langsung menghapus.
  add(form, "button", "btn-ghost flex-1", "Batal").value = "";
  add(form, "button", "btn-primary flex-1 bg-bad hover:bg-[#8f1f18]", action).value = "ya";

  dialog.addEventListener("click", (e) => e.target === dialog && dialog.close(""));
  document.body.append(dialog);
  dialog.showModal();
  return new Promise((resolve) =>
    dialog.addEventListener("close", () => {
      resolve(dialog.returnValue === "ya");
      dialog.remove();
    }),
  );
}
