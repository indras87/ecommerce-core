/*
 * Foto produk terbang masuk ke ikon keranjang di header. Hanya hiasan: barang sudah tersimpan sebelum ini jalan.
 * Dimuat saat dibutuhkan oleh VariantPicker, jadi GSAP tidak memberatkan halaman detail.
 */
import { gsap } from "gsap";

interface Flight {
  image: string;
  /** Tombol yang ditekan; titik awal bila foto produk sedang tidak terlihat. */
  button: HTMLElement;
  /** Jumlah yang benar-benar bertambah. */
  gained: number;
}

const THUMB = 46;

const element = (className: string, css: Partial<CSSStyleDeclaration> = {}) => {
  const el = document.createElement("span");
  el.className = className;
  Object.assign(el.style, css);
  return el;
};

/** Mulai dari foto produk bila cukup terlihat, selain itu dari tombol. */
function startBox(button: HTMLElement) {
  const photo = document.querySelector("[data-product-photo]")?.getBoundingClientRect();
  const headerBottom = document.querySelector("header")?.getBoundingClientRect().bottom ?? 0;
  if (photo && Math.min(photo.bottom, innerHeight) - Math.max(photo.top, headerBottom) > photo.height * 0.4) return photo;
  const b = button.getBoundingClientRect();
  return new DOMRect(b.left + b.width / 2 - 60, b.top + b.height / 2 - 75, 120, 150);
}

/** Selesai saat barang mendarat; percikan dan pantulan keranjang berlanjut sendiri. */
export function flyToCart({ image, button, gained }: Flight): Promise<void> {
  const cart = [...document.querySelectorAll<HTMLElement>("[data-cart]")].find((el) => el.getClientRects().length > 0);
  if (!cart || !image || matchMedia("(prefers-reduced-motion: reduce)").matches) return Promise.resolve();

  const from = startBox(button);
  const to = cart.getBoundingClientRect();
  const dx = to.left + to.width / 2 - (from.left + from.width / 2);
  const dy = to.top + to.height / 2 - (from.top + from.height / 2);

  // Panggung selebar layar yang memotong isinya, supaya halaman tidak pernah melebar.
  const stage = element("pointer-events-none fixed inset-0 z-50 overflow-hidden");
  stage.ariaHidden = "true";
  const lift = Math.min(150, from.width) / from.width;
  const small = THUMB / from.width;
  // item bergerak dan berbayang; bingkai putih di dalamnya dipotong, supaya foto tidak tenggelam di atas foto utama.
  const item = element("absolute", { left: `${from.left}px`, top: `${from.top}px`, width: `${from.width}px`, height: `${from.height}px`, filter: `drop-shadow(0 ${6 / lift}px ${9 / lift}px rgb(20 28 70 / 0.45))` });
  const frame = element("absolute inset-0 bg-white");
  const photo = element("absolute bg-nila-50 bg-cover bg-center", { inset: `${4 / lift}px`, backgroundImage: `url(${JSON.stringify(image)})` });
  frame.append(photo);
  item.append(frame);
  stage.append(item);
  document.body.append(stage);

  return new Promise((landed) => {
    // Potongan 4:5 menjadi lingkaran: sisi atas dan bawah dibuang agar persegi, lalu dibulatkan.
    const circle = (el: HTMLElement) => {
      const cut = Math.max(0, (el.offsetHeight - el.offsetWidth) / 2);
      return `inset(${cut}px 0px ${cut}px 0px round ${el.offsetWidth / 2}px)`;
    };
    // Titik tertinggi tepat di atas keranjang, tetapi tidak keluar dari layar.
    const top = dy - Math.min(34, to.top + to.height / 2 - THUMB / 2 - 5);
    const tl = gsap.timeline({ onComplete: () => stage.remove() });
    tl.fromTo([frame, photo], { clipPath: "inset(0px 0px 0px 0px round 0px)" }, { clipPath: (_, el) => circle(el), duration: 0.38, ease: "power3.out" });
    tl.to(item, { scale: lift, rotation: -8, y: -24, duration: 0.38, ease: "power3.out" }, 0);
    // x dan y beda irama, jadi lintasannya melengkung sampai tepat di atas keranjang.
    tl.to(item, { x: dx, duration: 0.6, ease: "power1.in" }, "terbang");
    tl.to(item, { y: top, duration: 0.6, ease: "power1.out" }, "terbang");
    tl.to(item, { scale: small, rotation: 14, duration: 0.6, ease: "power1.inOut" }, "terbang");
    // Keranjang bersiap menerima, lalu barang jatuh ke dalamnya.
    tl.to(cart.querySelector("svg"), { rotation: -14, transformOrigin: "30% 100%", duration: 0.2, ease: "power2.out" }, "-=0.18");
    tl.to(item, { y: dy + 2, scale: small * 0.35, opacity: 0.4, duration: 0.17, ease: "power2.in" });
    tl.add(() => {
      item.remove();
      landed();
      splash(stage, cart, gained);
    });
    tl.to({}, { duration: 1.2 });
  });
}

function splash(stage: HTMLElement, cart: HTMLElement, gained: number) {
  const box = cart.getBoundingClientRect();
  const center = { left: `${box.left + box.width / 2}px`, top: `${box.top + box.height / 2}px` };

  gsap.timeline({ overwrite: true })
    .to(cart.querySelector("svg"), { rotation: 9, y: 4, scaleY: 0.86, transformOrigin: "50% 100%", duration: 0.1, ease: "power2.out" })
    .to(cart.querySelector("svg"), { rotation: 0, y: 0, scaleY: 1, duration: 0.8, ease: "elastic.out(1.1, 0.4)", clearProps: "all" });
  gsap.fromTo(cart.querySelector("[data-testid=cart-count]"), { scale: 1.9 }, { scale: 1, duration: 0.6, ease: "back.out(2.4)", overwrite: true, clearProps: "scale,transform" });

  const sparks = Array.from({ length: 10 }, (_, i) => element(`absolute h-1.5 w-1.5 rounded-full ${i % 3 ? "bg-kunyit-400" : "bg-nila-900"}`, center));
  // Di ponsel keranjang ada di tepi bawah layar, jadi "+1" muncul di atasnya.
  const plusTop = box.bottom + 40 > innerHeight ? box.top - 34 : box.bottom + 2;
  const plus = element("absolute -translate-x-1/2 rounded-full bg-nila-900 px-2.5 py-0.5 text-sm font-bold text-white", { left: center.left, top: `${plusTop}px` });
  plus.textContent = `+${gained}`;
  stage.append(...sparks, plus);
  sparks.forEach((spark, i) => {
    const angle = (i / sparks.length) * Math.PI * 2 + 0.3;
    const reach = 34 + (i % 2) * 16;
    gsap.fromTo(spark, { scale: 1.2 }, { x: Math.cos(angle) * reach, y: Math.sin(angle) * reach, scale: 0, duration: 0.65, ease: "power2.out" });
  });
  gsap.timeline().from(plus, { y: -14, opacity: 0, duration: 0.3, ease: "back.out(2)" }).to(plus, { y: 10, opacity: 0, duration: 0.3, ease: "power1.in" }, "+=0.45");
}
