/* Gerak halaman Masuk dan Daftar. Hanya memperhatikan kolom mana yang difokus; isi form tidak pernah dibaca. */
import { gsap } from "gsap";

gsap.matchMedia().add("(prefers-reduced-motion: no-preference)", () => {
  const root = document.querySelector<HTMLElement>("[data-auth]");
  const scene = root?.querySelector<HTMLElement>("[data-scene]");
  if (!root || !scene) return;
  const listeners = new AbortController();
  const { signal } = listeners;
  const deck = scene.querySelector("[data-deck]")!;
  let cards = [...scene.querySelectorAll<HTMLElement>("[data-card]")];
  const perks = [...scene.querySelectorAll<HTMLElement>("[data-perk]")];
  const tilt = [-3, 5, -8, 9, -5, 7];

  gsap.from(cards, { y: 260, rotation: 25, opacity: 0, duration: 0.8, stagger: { each: 0.08, from: "end" }, ease: "back.out(1.3)" });
  gsap.from(perks, { scale: 0.6, opacity: 0, duration: 0.5, stagger: 0.15, delay: 0.7, ease: "back.out(2)" });
  gsap.to(scene.querySelector("[data-orbit]"), { rotation: 360, duration: 32, ease: "none", repeat: -1, transformOrigin: "50% 50%" });
  gsap.to(scene.querySelector("[data-disc]"), { scale: 1.06, duration: 2.8, ease: "sine.inOut", repeat: -1, yoyo: true });
  perks.forEach((perk, i) => gsap.to(perk, { y: i % 2 ? 9 : -9, duration: 2.2 + i * 0.4, ease: "sine.inOut", repeat: -1, yoyo: true, delay: 1.4 + i * 0.3 }));

  // Kartu teratas terbang ke samping lalu masuk ke bawah tumpukan.
  let covered = false;
  const shuffle = () => {
    if (covered || cards.length < 2) return;
    const [top, ...rest] = cards;
    cards = [...rest, top];
    gsap.timeline()
      .to(top, { xPercent: 105, rotation: 16, duration: 0.42, ease: "power2.out" })
      .add(() => cards.forEach((card, i) => (card.style.zIndex = String(cards.length - i))))
      .to(top, { xPercent: 0, rotation: () => tilt[(Math.random() * tilt.length) | 0], duration: 0.5, ease: "power2.inOut" });
    gsap.fromTo(rest[0], { scale: 0.96 }, { scale: 1, rotation: -3, duration: 0.6, delay: 0.25, ease: "back.out(2)" });
  };
  const timer = gsap.to({}, { duration: 3.4, repeat: -1, onRepeat: shuffle });

  // Kolom kata sandi difokus: kartu membalik, seolah menutup mata.
  const cover = (on: boolean) => {
    if (on === covered) return;
    covered = on;
    gsap.to(cards, { rotationY: on ? 180 : 0, duration: 0.7, stagger: 0.05, ease: "back.out(1.2)" });
    if (!on) timer.restart(true);
  };
  const isPassword = (el: EventTarget | null) => el instanceof HTMLInputElement && (el.type === "password" || el.name.toLowerCase().includes("password"));
  root.addEventListener("focusin", (e) => cover(isPassword(e.target)), { signal });
  root.addEventListener("focusout", (e) => !isPassword(e.relatedTarget) && cover(false), { signal });

  if (matchMedia("(hover: hover) and (pointer: fine)").matches) {
    const soft = { duration: 0.9, ease: "power3.out" };
    const rx = gsap.quickTo(deck, "rotationX", soft);
    const ry = gsap.quickTo(deck, "rotationY", soft);
    gsap.set(deck, { transformPerspective: 900, transformStyle: "preserve-3d" });
    root.addEventListener("pointermove", (e) => {
      const box = scene.getBoundingClientRect();
      ry(gsap.utils.clamp(-14, 14, ((e.clientX - box.left) / box.width - 0.5) * 20));
      rx(gsap.utils.clamp(-10, 10, ((e.clientY - box.top) / box.height - 0.5) * -16));
    }, { signal });
    root.addEventListener("pointerleave", () => [rx, ry].forEach((to) => to(0)), { signal });
    deck.addEventListener("click", shuffle, { signal });
  }
  return () => listeners.abort();
});
