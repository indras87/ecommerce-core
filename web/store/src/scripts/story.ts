/*
 * Cerita beranda. Tata letak dan bagian yang menempel (sticky) diatur CSS lewat varian `cerita:`,
 * jadi tanpa berkas ini, atau dengan "kurangi gerakan" aktif, halaman tetap utuh dan bisa dibaca.
 * Di sini hanya gerak yang mengikuti gulir.
 */
import { gsap } from "gsap";
import { ScrollTrigger } from "gsap/ScrollTrigger";
import { SplitText } from "gsap/SplitText";

gsap.registerPlugin(ScrollTrigger, SplitText);

// Harus sama dengan @custom-variant cerita di global.css.
const STORY = "(prefers-reduced-motion: no-preference) and (scripting: enabled) and (min-height: 32rem)";
const OUT = "power4.out";

const find = <T extends Element = HTMLElement>(selector: string, root: ParentNode = document) => root.querySelector<T>(selector);
const all = <T extends Element = HTMLElement>(selector: string, root: ParentNode = document) => [...root.querySelectorAll<T>(selector)];
/** Gerak yang selesai saat bagian sudah terlihat penuh, jadi isinya diam ketika dibaca. */
const entering = (trigger: Element, end = "top 25%") => ({ trigger, start: "top bottom", end, scrub: 0.6 });

gsap.matchMedia().add({ story: STORY, wide: "(min-width: 64rem)" }, (context) => {
  const { story, wide } = context.conditions as { story: boolean; wide: boolean };
  if (!story) return;
  hero(wide);
  const stops = [outfit(wide), info(), vouchers(), discount(wide)];
  highlight(wide);
  weekend(wide);
  arrival();
  reveals();
  return () => stops.forEach((stop) => stop?.());
});

/** Foto terbuka seperti tirai sampai layar menjadi satu warna dengan adegan berikutnya. */
function hero(wide: boolean) {
  const root = find("[data-hero]");
  if (!root) return;
  const stage = find("[data-stage]", root)!;
  const text = find("[data-text]", root)!;
  const [first, second] = all("[data-photo]", root);
  const tl = gsap.timeline({ defaults: { ease: "none" }, scrollTrigger: { trigger: root, start: "top top+=140", end: "bottom bottom", scrub: 0.6, invalidateOnRefresh: true } });
  if (wide) {
    tl.to(first, { xPercent: -101 }, 0);
    if (second) tl.to(second, { xPercent: 101 }, 0);
    tl.to(text, { scale: 1.45 }, 0);
  } else {
    tl.to(first, { yPercent: -101 }, 0).to(text, { y: () => stage.offsetHeight / 2 - (text.offsetTop + text.offsetHeight / 2) }, 0);
  }
}

/** Tiap barang masuk ke tumpukan di tengah, lalu tumpukan menyebar menjadi satu setelan. */
function outfit(wide: boolean) {
  const root = find("[data-outfit]");
  if (!root) return;
  const stage = find("[data-stage]", root)!;
  const photos = all("[data-photo]", root);
  const labels = all("[data-label]", root);
  const tilt = [-4, 3, -2, 2];
  const shades = ["--color-nila-700", "--color-nila-900", "--color-nila-600", "--color-nila-700"];
  const color = (name: string) => getComputedStyle(document.documentElement).getPropertyValue(name).trim();

  // offset* tidak terpengaruh transform, jadi aman dihitung ulang kapan pun ukuran layar berubah.
  const toCenter = (el: HTMLElement) => ({
    x: stage.clientWidth / 2 - (el.offsetLeft + el.offsetWidth / 2),
    y: stage.clientHeight / 2 - (el.offsetTop + el.offsetHeight / 2),
    scale: Math.min((stage.clientHeight * (wide ? 0.72 : 0.5)) / el.offsetHeight, (stage.clientWidth * 0.82) / el.offsetWidth),
  });

  // Disembunyikan sejak awal: di dalam timeline, elemen stagger baru diatur saat gilirannya tiba.
  gsap.set(all("[data-word]", root), { yPercent: 115 });
  gsap.set(all("[data-final]", root), { opacity: 0, y: 24 });

  const tl = gsap.timeline({
    defaults: { ease: "none" },
    scrollTrigger: { trigger: root, start: "top bottom", end: "bottom bottom", scrub: 0.6, invalidateOnRefresh: true },
  });
  photos.forEach((photo, i) => {
    const at = i * 1.6;
    const words = all("[data-word]", labels[i]);
    tl.fromTo(
      photo,
      { x: () => toCenter(photo).x, y: () => toCenter(photo).y + stage.clientHeight * 1.05, scale: () => toCenter(photo).scale, rotation: tilt[i] * 4 },
      { x: () => toCenter(photo).x, y: () => toCenter(photo).y, scale: () => toCenter(photo).scale, rotation: tilt[i], duration: 1, ease: "power2.out" },
      at,
    );
    tl.to(words, { yPercent: 0, duration: 0.5, stagger: 0.08, ease: "power2.out" }, at + 0.35);
    tl.to(words, { yPercent: -115, duration: 0.4, ease: "power2.in" }, at + 1.6);
    if (i > 0) tl.to(stage, { backgroundColor: color(shades[i]), duration: 0.6 }, at);
  });
  const end = photos.length * 1.6 + 0.1;
  tl.to(photos, { x: 0, y: 0, scale: 1, rotation: 0, duration: 1.1, stagger: 0.08, ease: "power2.inOut" }, end);
  tl.to(all("[data-final]", root), { opacity: 1, y: 0, duration: 0.5, stagger: 0.06, ease: "power2.out" }, end + 0.9);
  tl.to({}, { duration: 0.7 });

  return endOnFocus(root, tl);
}

/** Fokus keyboard langsung ke akhir adegan, saat semua isi dan tautannya terlihat. */
function endOnFocus(root: HTMLElement, tl: gsap.core.Timeline) {
  const onFocus = (e: FocusEvent) => {
    if ((e.target as Element).matches(":focus-visible")) window.scrollTo({ top: tl.scrollTrigger!.end, behavior: "instant" });
  };
  root.addEventListener("focusin", onFocus);
  return () => root.removeEventListener("focusin", onFocus);
}

/**
 * Ganti tiap angka dengan gulungan 0-9 seperti odometer. Lebar teks tetap, dan teks aslinya
 * tetap terbaca oleh pembaca layar. `restore` mengembalikan teks biasa.
 */
function odometer(el: HTMLElement) {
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

/** Gulungan berputar sampai angka sebenarnya; angka paling kanan berhenti terakhir. */
function rollAll(root: ParentNode, tl: gsap.core.Timeline, at: (i: number) => number) {
  const rolls = all("[data-roll]", root).map(odometer);
  rolls.forEach(({ columns }, i) => columns.length && tl.to(columns, { yPercent: -90, duration: 1.1, stagger: 0.09, ease: "power3.inOut" }, at(i)));
  const restore = () => rolls.forEach((r) => r.restore());
  tl.eventCallback("onComplete", restore);
  return restore;
}

/** Info ongkir dan retur terbuka dari tengah, lalu truk melaju dan menyalakan tiap layanan yang dilewati. */
function info() {
  const root = find("[data-info]");
  if (!root) return;
  const panels = all("[data-panel]", root);
  const intro = gsap.timeline({ scrollTrigger: { trigger: root, start: "top 82%", once: true } });
  panels.forEach((panel, i) => {
    intro.from(panel, { clipPath: i % 2 ? "inset(0% 100% 0% 0%)" : "inset(0% 0% 0% 100%)", duration: 0.9, ease: OUT }, 0);
    intro.from(panel.children, { y: 28, opacity: 0, duration: 0.7, stagger: 0.08, ease: OUT }, 0.2 + i * 0.12);
  });
  const restore = rollAll(root, intro, (i) => 0.25 + i * 0.12);

  const delivery = find("[data-delivery]", root)!;
  const lane = find("[data-lane]", delivery)!;
  const truck = find<SVGElement>("[data-truck]", lane)!;
  const width = truck.clientWidth;
  const drive = gsap.timeline({ defaults: { ease: "none", duration: 1 }, scrollTrigger: { trigger: delivery, start: "top 92%", end: "top 48%", scrub: 0.8, invalidateOnRefresh: true } });
  drive.fromTo(truck, { x: -width }, { x: () => lane.clientWidth - width - 16 }, 0);
  drive.fromTo(find("[data-trail]", lane), { scaleX: 0 }, { scaleX: () => (lane.clientWidth - width) / lane.clientWidth }, 0);
  // Satu putaran roda = kelilingnya, jadi roda tidak terlihat selip.
  drive.fromTo(all<SVGElement>("[data-wheel]", truck), { rotation: 0, transformOrigin: "50% 50%" }, { rotation: () => (lane.clientWidth / (Math.PI * width * (15 / 84))) * 360 }, 0);
  all("li", delivery).forEach((item, i) => drive.from(item, { opacity: 0, y: 14, duration: 0.18, ease: "power2.out" }, 0.12 + i * 0.3));
  return restore;
}

/** Voucher naik berurutan, angkanya berputar, lalu kodenya dicap. */
function vouchers() {
  const root = find("[data-vouchers]");
  if (!root) return;
  const tl = gsap.timeline({ scrollTrigger: { trigger: root, start: "top 88%", once: true } });
  all("li", root).forEach((item, i) => {
    tl.from(item.firstElementChild, { y: 32, opacity: 0, duration: 0.7, ease: OUT }, i * 0.15);
    // Membesar dari tepi kanan ke dalam, supaya halaman tidak melebar.
    tl.from(find("[data-code]", item), { scale: 1.7, rotation: -14, transformOrigin: "100% 50%", opacity: 0, duration: 0.5, ease: "back.out(1.6)" }, 0.55 + i * 0.15);
  });
  return rollAll(root, tl, (i) => 0.1 + i * 0.15);
}

function highlight(wide: boolean) {
  const root = find("[data-highlight]");
  if (!root) return;
  gsap.from(find("[data-circle]", root), { scale: 0.6, ease: "none", scrollTrigger: entering(root) });
  gsap.from(find("[data-photo]", root), { ...(wide ? { xPercent: 45 } : { yPercent: 25 }), ease: "none", scrollTrigger: entering(root) });
  // Kawung berputar selama bagian ini di layar.
  gsap.fromTo(all("[data-kawung]", root), { rotation: -90 }, { rotation: 90, ease: "none", scrollTrigger: { trigger: root, start: "top bottom", end: "bottom top", scrub: 0.6 } });
}

/** Angka raksasa mendarat ke dalam bingkai. */
function discount(wide: boolean) {
  const root = find("[data-discount]");
  if (!root) return;
  const photo = find("[data-photo]", root);
  const tl = gsap.timeline({
    defaults: { ease: "none" },
    scrollTrigger: wide ? { trigger: root, start: "top 80%", end: "bottom bottom+=20%", scrub: 0.6 } : entering(root, "center center"),
  });
  if (photo) tl.from(photo, { xPercent: -100, duration: 1, ease: "power2.out" }, 0);
  tl.from(find("[data-number]", root), { scale: wide ? 3.4 : 1.8, opacity: 0, duration: 1, ease: "power2.in" }, 0.2);
  tl.fromTo(find("[data-frame]", root), { clipPath: "inset(0% 50% 0% 50%)" }, { clipPath: "inset(0% 0% 0% 0%)", duration: 0.5, ease: "power2.out" }, 1.2);
  tl.from(all("[data-final]", root), { opacity: 0, y: 20, duration: 0.4, stagger: 0.1, ease: "power2.out" }, 1.4);
  return endOnFocus(root, tl);
}

/** Bagian akhir pekan: huruf masuk satu per satu dengan pelan. */
function weekend(wide: boolean) {
  const root = find("[data-weekend]");
  if (!root) return;
  const word = find("[data-word]", root);
  if (word) {
    const { chars } = SplitText.create(word, { type: "chars", aria: "none" });
    gsap.from(chars, { ...(wide ? { xPercent: 110 } : { yPercent: 110 }), stagger: 0.25, ease: "power2.out", scrollTrigger: entering(root, "top 40%") });
  }
  gsap.from(find("[data-card]", root), { y: 140, ease: "none", scrollTrigger: entering(root, "top 10%") });
  gsap.fromTo(find("[data-photo]", root), { clipPath: "inset(100% 0% 0% 0%)" }, { clipPath: "inset(0% 0% 0% 0%)", ease: "none", scrollTrigger: entering(root) });
}

function arrival() {
  const root = find("[data-arrival]");
  if (!root) return;
  const [left, right] = all("[data-photo]", root);
  const tl = gsap.timeline({ defaults: { ease: "none", duration: 1 }, scrollTrigger: entering(root, "top 20%") });
  tl.from(left, { xPercent: -100 }, 0).from(right, { xPercent: 100 }, 0);
  tl.from(find("[data-circle]", root), { scale: 0.3 }, 0);
  tl.fromTo(find("[data-title]", root), { clipPath: "inset(0% 50% 0% 50%)" }, { clipPath: "inset(0% 0% 0% 0%)", duration: 0.5 }, 0.5);
}

/** Judul dan label pelengkap muncul sekali. */
function reveals() {
  for (const title of all("[data-story] .section-title")) {
    const { words } = SplitText.create(title, { type: "words", mask: "words" });
    gsap.from(words, { yPercent: 110, duration: 0.8, stagger: 0.06, ease: OUT, scrollTrigger: { trigger: title, start: "top 88%", once: true } });
  }
  for (const card of all("[data-complement]")) {
    gsap.from(all("[data-word]", card), { xPercent: -115, opacity: 0, duration: 0.7, stagger: 0.1, ease: OUT, scrollTrigger: { trigger: card, start: "top 55%", once: true } });
  }
}
