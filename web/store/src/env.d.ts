/// <reference types="astro/client" />
/// <reference types="@clerk/astro/env" />

interface ImportMetaEnv {
  readonly API_URL: string;
  readonly PUBLIC_API_URL: string;
  readonly PUBLIC_CLOUDINARY_CLOUD_NAME: string;
  readonly PUBLIC_CLOUDINARY_UPLOAD_PRESET: string;
  readonly PUBLIC_CLOUDINARY_API_HOST?: string;
  /** Alamat publik toko (https). Kosong: tidak diindeks mesin pencari. */
  readonly PUBLIC_SITE_URL?: string;
}

declare namespace App {
  interface Locals {
    /** Diisi getBanners(): satu panggilan API per permintaan halaman. */
    banners?: Promise<import("./lib/banners").Banners>;
    /** Diisi getCategories(). */
    categories?: Promise<import("@core/shared").Category[]>;
  }
}
