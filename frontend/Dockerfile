# syntax=docker/dockerfile:1

# Desarrollo: el código se monta desde el host.
FROM node:26-trixie-slim AS dev
WORKDIR /app

FROM dev AS build
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# Producción: archivos estáticos y proxy al backend.
FROM nginx:stable-alpine AS prod
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
