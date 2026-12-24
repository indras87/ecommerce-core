# Satu berkas untuk toko dan admin: --build-arg APP=store atau APP=admin.
ARG REGISTRY=docker.io/library
FROM ${REGISTRY}/node:26-alpine AS build
ARG APP
# Nilai berikut tertanam saat build: ganti nilai berarti image dibuat ulang.
ARG API_URL
ARG PUBLIC_API_URL
ARG PUBLIC_SITE_URL
ARG PUBLIC_CLERK_PUBLISHABLE_KEY
ARG PUBLIC_CLERK_SIGN_IN_URL=/sign-in
ARG PUBLIC_CLERK_SIGN_UP_URL=/sign-up
ARG PUBLIC_CLOUDINARY_CLOUD_NAME
ARG PUBLIC_CLOUDINARY_UPLOAD_PRESET
ARG PUBLIC_CLOUDINARY_API_HOST
ARG PUBLIC_SHIPPING_SIMULATION=false
ARG SITE_HOST
RUN npm install -g pnpm@12.23.0
WORKDIR /web
COPY . .
RUN pnpm install --frozen-lockfile && pnpm --filter ${APP} build

FROM ${REGISTRY}/node:26-alpine
ARG APP
ENV HOST=0.0.0.0 PORT=4321 NODE_ENV=production
WORKDIR /web
COPY --from=build /web /web
WORKDIR /web/${APP}
USER node
EXPOSE 4321
CMD ["node", "dist/server/entry.mjs"]
