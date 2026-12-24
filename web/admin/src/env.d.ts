/// <reference types="astro/client" />
/// <reference types="@clerk/astro/env" />

interface ImportMetaEnv {
  readonly API_URL: string;
  readonly PUBLIC_API_URL: string;
  readonly PUBLIC_CLOUDINARY_CLOUD_NAME: string;
  readonly PUBLIC_CLOUDINARY_UPLOAD_PRESET: string;
  readonly PUBLIC_CLOUDINARY_API_HOST?: string;
  readonly PUBLIC_STORE_URL?: string;
}

interface CustomJwtSessionClaims {
  metadata?: { role?: string };
}
