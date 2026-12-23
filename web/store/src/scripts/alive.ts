/*
 * Gerak saat halaman diam dan saat disorot kursor. Dipanggil dari story.ts, jadi ikut mati bila gerak dikurangi.
 * Tiap gerak memakai elemen sendiri di dalam elemen yang digerakkan gulir, supaya keduanya tidak berebut transform.
 */
import { gsap } from "gsap";

const all = <T extends Element = HTMLElement>(selector: string, root: ParentNode) => [...root.querySelectorAll<T>(selector)];

/**
 * Ganti tiap angka dengan gulungan 0-9 seperti odometer. Lebar teks tetap, dan teks aslinya
 * tetap terbaca oleh pembaca layar. `restore` mengembalikan teks biasa.
 */
export function odometer(el: HTMLElement) {
  const text = el.textContent ?? "";
  const columns: HTMLElement[] = [];
  const span = (className: string, content = "") => Object.assign(document.createElement("span"), { className, textContent: content });
  const visual = span("");
  visual.ariaHidden = "true";
  // Tiap kata dibungkus nowrap, supaya baris tidak putus di antara gulungan ("Rp 25.000" memakai spasi tetap).
  let word = visual.appendChild(span("whitespace-nowrap"));
  for (const char of text) {
    if (char === " ") {
      visual.append(char);
      word = visual.appendChild(span("whitespace-nowrap"));
      continue;
    }
    if (!/\d/.test(char)) {
      word.append(char);
      continue;
    }
    const cell = span("relative inline-block overflow-clip");
    const column = span("absolute inset-x-0 top-0");
    for (let i = 1; i <= 10; i++) column.append(span("block", String((Number(char) + i) % 10)));
    cell.append(span("invisible", char), column);
    word.append(cell);
    columns.push(column);
  }
  el.replaceChildren(span("sr-only", text), visual);
  return { columns, restore: () => void (el.textContent = text) };
}

/** Bolak-balik pelan tanpa henti. */
const sway = (targets: gsap.TweenTarget, vars: gsap.TweenVars) => gsap.to(targets, { ease: "sine.inOut", repeat: -1, yoyo: true, paused: true, ...vars });
/** Putaran tetap tanpa henti. */
const spin = (targets: gsap.TweenTarget, duration: number) => gsap.to(targets, { rotation: 360, duration, ease: "none", repeat: -1, paused: true, transformOrigin: "50% 50%" });
/** Foto membesar dan mengecil pelan di dalam bingkainya; foto kedua berlawanan irama. */
const drift = (root: HTMLElement) => all("[data-drift]", root).map((img, i) => sway(img, { scale: 1.14, duration: 7 + i * 1.5 }));

type Animation = gsap.core.Tween | gsap.core.Timeline;
type Section = (root: HTMLElement, on: On) => Animation[];
type On = (el: Element, type: "pointerenter" | "pointerleave" | "pointermove", run: (e: PointerEvent) => void) => void;

const sections: Record<string, Section> = {
  hero(root, on) {
    const line = all<SVGPathElement>("[data-scribble] path", root);
    const scribble = gsap.timeline({ repeat: -1, paused: true, delay: 0.9 });
    scribble.fromTo(line, { strokeDashoffset: 1 }, { strokeDashoffset: 0, duration: 0.7, ease: "power2.inOut" });
    scribble.to(line, { strokeDashoffset: -1, duration: 0.5, ease: "power2.inOut" }, "+=4.5");

    // Foto bergeser sedikit melawan kursor, jadi terasa punya kedalaman.
    all("[data-photo]", root).forEach((photo) => {
      const img = photo.querySelector("[data-drift]");
      const x = gsap.quickTo(img, "xPercent", { duration: 0.8, ease: "power3.out" });
      on(root, "pointermove", (e) => x((0.5 - e.clientX / innerWidth) * 6));
      on(root, "pointerleave", () => x(0));
    });
    all("[data-hop]", root).forEach((word) => on(word, "pointerenter", () => hop(word, -10)));
    return [scribble, ...drift(root)];
  },

  info(root, on) {
    const [bands] = all("[data-bands]", root);
    const [rig] = all("[data-rig]", root);
    const spinners = all<SVGElement>("[data-spin]", root);
    const [beam] = all<SVGElement>("[data-beam]", root);
    // Jarak antargaris 96px pada kemiringan 115 derajat = 105,92px mendatar.
    const idle: Animation[] = bands ? [gsap.to(bands, { x: 105.92, duration: 6, ease: "none", repeat: -1, paused: true })] : [];
    // Mesin menyala: badan bergetar halus, knalpot mengepul.
    idle.push(sway(all("[data-body]", root), { y: -1.1, duration: 0.16 }));
    idle.push(gsap.fromTo(all("[data-puff]", root), { x: 0, y: 0, scale: 0.6, opacity: 0.7 }, { x: -20, y: -13, scale: 2.4, opacity: 0, duration: 1.5, ease: "power1.out", stagger: { each: 0.5, repeat: -1 }, paused: true }));

    // Sorot satu layanan: truk menjemput ke sana dengan lampu menyala.
    const drive = (x: number) => {
      const now = Number(gsap.getProperty(rig, "x"));
      const turn = ((x - now) / (Math.PI * rig.clientWidth * (15 / 84))) * 360;
      gsap.to(rig, { x, duration: 0.9, ease: "power2.inOut", overwrite: true });
      gsap.to(spinners, { rotation: `+=${turn}`, transformOrigin: "50% 50%", duration: 0.9, ease: "power2.inOut", overwrite: true });
      gsap.to(beam, { opacity: x === 0 ? 0 : 0.8, duration: 0.3, overwrite: true });
    };
    all("[data-delivery] li", root).forEach((item) =>
      on(item, "pointerenter", () => {
        const box = rig.getBoundingClientRect();
        const target = item.getBoundingClientRect();
        const now = Number(gsap.getProperty(rig, "x"));
        drive(now + target.left + target.width / 2 - (box.left + box.width / 2));
      }),
    );
    all("[data-delivery] ul", root).forEach((list) => on(list, "pointerleave", () => drive(0)));
    all("[data-panel]", root).forEach((panel) => on(panel, "pointerenter", () => reroll(panel)));
    return idle;
  },

  vouchers(root, on) {
    all("li", root).forEach((item) =>
      on(item, "pointerenter", () => {
        reroll(item);
        gsap.fromTo(all("[data-code]", item), { scale: 1.18, rotation: -7 }, { scale: 1, rotation: 0, duration: 0.6, ease: "back.out(2.5)", overwrite: true });
      }),
    );
    return [];
  },

  highlight(root, on) {
    const kawung = all<SVGElement>("[data-kawung] svg", root);
    const [photo] = all("[data-photo]", root);
    const [float] = all("[data-float]", root);
    const [shadow] = all("[data-shadow]", root);
    const petals = all<SVGElement>("[data-petal]", root);

    const tilt = { duration: 0.6, ease: "power3.out" };
    gsap.set(float, { transformPerspective: 900 });
    const rx = gsap.quickTo(float, "rotationX", tilt);
    const ry = gsap.quickTo(float, "rotationY", tilt);
    const sx = gsap.quickTo(shadow, "x", tilt);
    on(photo, "pointermove", (e) => {
      const box = photo.getBoundingClientRect();
      const x = (e.clientX - box.left) / box.width - 0.5;
      rx(((e.clientY - box.top) / box.height - 0.5) * -10);
      ry(x * 12);
      sx(x * -18);
    });
    on(photo, "pointerleave", () => [rx, ry, sx].forEach((to) => to(0)));

    // Kelopak kawung mekar selama lingkarannya disorot.
    const bloom = (scale: number) => gsap.to(petals, { scale, transformOrigin: "100% 100%", duration: 0.5, stagger: 0.03, ease: "back.out(2)", overwrite: true });
    all("[data-circle]", root).forEach((circle) => {
      on(circle, "pointerenter", () => bloom(1.18));
      on(circle, "pointerleave", () => bloom(1));
    });
    return [
      ...kawung.map((k, i) => spin(k, 22 + i * 6)),
      sway(float, { y: -9, duration: 2.6 }),
      sway(shadow, { scale: 0.975, duration: 2.6 }),
      gsap.fromTo(all("[data-ring]", root), { scale: 1, opacity: 0.9 }, { scale: 1.16, opacity: 0, duration: 2.2, ease: "power2.out", repeat: -1, repeatDelay: 1, paused: true }),
    ];
  },

  weekend(root, on) {
    // Huruf sudah dipecah story.ts; isi tiap huruf dibungkus lagi supaya bisa bergelombang sendiri.
    const letters = all("[data-word] > *", root).map((char) => {
      const inner = Object.assign(document.createElement("span"), { className: "inline-block" });
      inner.append(...char.childNodes);
      char.append(inner);
      return inner;
    });
    letters.forEach((letter) =>
      on(letter, "pointerenter", () => gsap.fromTo(letter, { color: "#fff", scale: 1.12 }, { color: "", scale: 1, duration: 0.9, ease: "elastic.out(1, 0.5)", overwrite: "auto", clearProps: "color" })),
    );
    const sways = all("[data-sway]", root);
    const calm = sways.map((card) => gsap.fromTo(card, { rotation: -1.8, transformOrigin: "50% -20%" }, { rotation: 1.8, duration: 2.8, ease: "sine.inOut", repeat: -1, yoyo: true, paused: true }));
    all("[data-card]", root).forEach((card) => {
      on(card, "pointerenter", () => gsap.to(sways, { scale: 1.05, duration: 0.5, ease: "back.out(2)", overwrite: "auto" }));
      on(card, "pointerleave", () => gsap.to(sways, { scale: 1, duration: 0.4, ease: "power2.out", overwrite: "auto" }));
    });
    return [...calm, ...drift(root), sway(letters, { x: 7, duration: 1.5, stagger: { each: 0.22, repeat: -1, yoyo: true }, repeat: 0 })];
  },

  arrival(root, on) {
    const orbit = spin(all("[data-orbit]", root), 26);
    const title = all("[data-title]", root);
    const bump = gsap.timeline({ repeat: -1, repeatDelay: 3.6, paused: true, delay: 1.5 });
    bump.to(title, { rotation: -3, scale: 1.05, duration: 0.25, ease: "power2.out" }).to(title, { rotation: 0, scale: 1, duration: 0.9, ease: "elastic.out(1, 0.45)" });
    const faster = (speed: number) => gsap.to(orbit, { timeScale: speed, duration: 0.6 });
    const middle = title[0]?.parentElement;
    if (middle) {
      on(middle, "pointerenter", () => {
        faster(5);
        bump.restart();
      });
      on(middle, "pointerleave", () => faster(1));
    }
    all("[data-photo]", root).forEach((photo) => {
      const img = photo.querySelector("[data-drift]");
      const y = gsap.quickTo(img, "yPercent", { duration: 0.8, ease: "power3.out" });
      on(photo, "pointermove", (e) => {
        const box = photo.getBoundingClientRect();
        y((0.5 - (e.clientY - box.top) / box.height) * 6);
      });
      on(photo, "pointerleave", () => y(0));
    });
    return [orbit, bump, ...drift(root)];
  },
};

function hop(el: Element, y: number) {
  gsap.timeline({ overwrite: true }).to(el, { y, duration: 0.18, ease: "power2.out" }).to(el, { y: 0, duration: 0.7, ease: "elastic.out(1, 0.45)" });
}

/** Putar ulang angka; dilewati selagi masih berputar. */
function reroll(root: Element) {
  for (const el of all("[data-roll]", root)) {
    if (el.childElementCount) continue;
    const { columns, restore } = odometer(el);
    if (columns.length) gsap.to(columns, { yPercent: -90, duration: 0.9, stagger: 0.07, ease: "power3.inOut", onComplete: restore });
    else restore();
  }
}

/** Nyalakan semua bagian. Gerak diam hanya berjalan selama bagiannya terlihat, supaya hemat baterai. */
export function alive() {
  const listeners = new AbortController();
  const canHover = matchMedia("(hover: hover) and (pointer: fine)").matches;
  const on: On = (el, type, run) => {
    if (canHover) el.addEventListener(type, run as EventListener, { signal: listeners.signal });
  };
  const running = new Map<Element, Animation[]>();
  const observer = new IntersectionObserver((entries) => {
    for (const { target, isIntersecting } of entries) running.get(target)?.forEach((a) => (isIntersecting ? a.play() : a.pause()));
  });
  for (const [name, start] of Object.entries(sections)) {
    for (const root of all(`[data-${name}]`, document)) {
      running.set(root, start(root, on));
      observer.observe(root);
    }
  }
  return () => {
    observer.disconnect();
    listeners.abort();
  };
}
