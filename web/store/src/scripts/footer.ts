/* Gerak footer: bola kuning memantul di atas kalimat penutup, dan bidang kawung yang menanggapi kursor. */
import { gsap } from "gsap";

const all = (selector: string, root: ParentNode) => [...root.querySelectorAll<HTMLElement>(selector)];

export function start(footer: HTMLElement) {
  const canHover = matchMedia("(hover: hover) and (pointer: fine)").matches;
  const line = footer.querySelector<HTMLElement>("[data-line]");
  const field = footer.querySelector<HTMLElement>("[data-field]");
  if (line) bounce(line, canHover);
  if (field) kawung(field, footer, canHover);
}

function whileVisible(el: Element, threshold: number, run: (visible: boolean) => void) {
  new IntersectionObserver(([entry]) => run(entry.isIntersecting), { threshold }).observe(el);
}

function bounce(line: HTMLElement, canHover: boolean) {
  const words = all("[data-kata]", line);
  const ball = line.querySelector<HTMLElement>("[data-bola]")!;
  const dim = getComputedStyle(document.documentElement).getPropertyValue("--color-nila-600").trim();
  const flash = getComputedStyle(document.documentElement).getPropertyValue("--color-kunyit-400").trim();
  let visible = false;
  let tour: gsap.core.Timeline;

  /** Letak bola di atas sebuah kata, dihitung dari tempat asalnya di akhir kalimat. offset* tidak terpengaruh transform. */
  const above = (word: HTMLElement) => {
    const size = parseFloat(getComputedStyle(line).fontSize);
    return {
      x: word.offsetLeft + word.offsetWidth / 2 - (ball.offsetLeft + ball.offsetWidth / 2),
      // Puncak huruf kira-kira 0,15em di bawah tepi atas kotaknya.
      y: word.offsetTop + size * 0.15 - (ball.offsetTop + ball.offsetHeight),
    };
  };

  /** Satu lompatan: datar lurus, tegak melambung, gepeng saat mendarat. */
  function hop(tl: gsap.core.Timeline, from: { y: number }, to: { x: number; y: number }, duration: number, height: number, word?: HTMLElement, color = flash) {
    const at = tl.duration();
    tl.to(ball, { x: to.x, duration, ease: "none" }, at);
    tl.to(ball, { y: Math.min(from.y, to.y) - height, scaleX: 0.92, scaleY: 1.1, duration: duration / 2, ease: "power2.out" }, at);
    tl.to(ball, { y: to.y, duration: duration / 2, ease: "power2.in" }, at + duration / 2);
    tl.fromTo(ball, { scaleX: 1.3, scaleY: 0.66 }, { scaleX: 1, scaleY: 1, duration: 0.22, ease: "power2.out", immediateRender: false }, at + duration);
    if (word) {
      tl.fromTo(word, { scaleY: 0.86, color }, { scaleY: 1, color: "#fff", duration: 0.7, ease: "elastic.out(1, 0.45)", immediateRender: false }, at + duration);
    }
  }

  function build(first: boolean) {
    const size = parseFloat(getComputedStyle(line).fontSize);
    const tl = gsap.timeline({ paused: true, repeat: -1, repeatDelay: 5 });
    let at = { x: 0, y: 0 };
    words.forEach((word) => {
      const to = above(word);
      hopFrom(tl, at, to, 0.44, size * 0.75, word);
      at = to;
    });
    // Mendarat sebagai titik, dengan dua pantulan kecil.
    hopFrom(tl, at, { x: 0, y: 0 }, 0.46, size * 0.5);
    hopFrom(tl, { x: 0, y: 0 }, { x: 0, y: 0 }, 0.3, size * 0.28);
    hopFrom(tl, { x: 0, y: 0 }, { x: 0, y: 0 }, 0.18, size * 0.1);
    if (first) gsap.set(words, { color: dim });
    return tl;
  }
  // Kata bergoyang lebih lama daripada jeda antarlompatan, jadi posisi waktu dihitung sendiri.
  let clock = 0;
  function hopFrom(tl: gsap.core.Timeline, from: { x: number; y: number }, to: { x: number; y: number }, duration: number, height: number, word?: HTMLElement) {
    if (tl.duration() === 0) clock = 0;
    const part = gsap.timeline();
    hop(part, from, to, duration, height, word);
    tl.add(part, clock);
    clock += duration + 0.03;
  }

  gsap.set(words, { transformOrigin: "50% 100%" });
  tour = build(true);
  whileVisible(line, 0.6, (now) => {
    visible = now;
    if (now) tour.play();
    else tour.pause();
  });

  // Ukuran huruf ikut lebar layar, jadi lintasan dihitung ulang.
  let width = innerWidth;
  addEventListener("resize", () => {
    if (innerWidth === width) return;
    width = innerWidth;
    tour.kill();
    gsap.set(words, { scaleY: 1, color: "#fff" });
    gsap.set(ball, { x: 0, y: 0, scaleX: 1, scaleY: 1 });
    tour = build(false);
    if (visible) tour.play();
  });

  if (!canHover) return;
  // Sorot satu kata: bola melompat ke sana; tinggalkan kalimatnya, bola pulang lalu berkeliling lagi.
  let jump: gsap.core.Timeline | undefined;
  const jumpTo = (to: { x: number; y: number }, word?: HTMLElement) => {
    tour.pause();
    jump?.kill();
    gsap.set(words, { color: "#fff", scaleY: 1 });
    jump = gsap.timeline();
    hop(jump, { y: Number(gsap.getProperty(ball, "y")) }, to, 0.4, parseFloat(getComputedStyle(line).fontSize) * 0.45, word);
    return jump;
  };
  words.forEach((word) => word.addEventListener("pointerenter", () => jumpTo(above(word), word)));
  line.addEventListener("pointerleave", () => {
    if (!jump) return;
    jumpTo({ x: 0, y: 0 }).call(() => {
      jump = undefined;
      gsap.delayedCall(3, () => {
        if (!jump && visible) tour.restart();
      });
    });
  });
}

function kawung(field: HTMLElement, footer: HTMLElement, canHover: boolean) {
  const cells = all("[data-cell]", field);
  const css = getComputedStyle(document.documentElement);
  const idle = css.getPropertyValue("--color-nila-700").trim();
  const lit = css.getPropertyValue("--color-kunyit-400").trim();
  // Motifnya simetris tiap 90 derajat, jadi putarannya menyambung mulus.
  const wave = gsap.to(all("svg", field), { rotation: 90, duration: 1.6, ease: "power2.inOut", stagger: { each: 0.14, from: "start", grid: [3, 6] }, repeat: -1, repeatDelay: 1.4, paused: true });
  whileVisible(field, 0.2, (now) => void (now ? wave.play() : wave.pause()));
  if (!canHover) return;

  const mix = gsap.utils.interpolate(idle, lit);
  const reach = 150;
  footer.addEventListener("pointermove", (e) => {
    for (const cell of cells) {
      const box = cell.parentElement!.getBoundingClientRect();
      const distance = Math.hypot(e.clientX - (box.left + cell.offsetLeft - field.offsetLeft + cell.offsetWidth / 2), e.clientY - (box.top + cell.offsetTop - field.offsetTop + cell.offsetHeight / 2));
      const near = Math.max(0, 1 - distance / reach);
      gsap.to(cell, { color: mix(near), scale: 1 + near * 0.22, duration: 0.35, ease: "power2.out", overwrite: true });
    }
  });
  footer.addEventListener("pointerleave", () => gsap.to(cells, { color: idle, scale: 1, duration: 0.6, ease: "power2.out", overwrite: true }));
}
