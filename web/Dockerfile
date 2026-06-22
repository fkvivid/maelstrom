FROM node:22-alpine AS build

WORKDIR /app

ARG VITE_PLAYLIST_URL=http://localhost:8080/live/master.m3u8
ENV VITE_PLAYLIST_URL=$VITE_PLAYLIST_URL

COPY package.json package-lock.json ./
RUN npm ci

COPY . .
RUN npm run build

FROM nginx:1.27-alpine

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html

EXPOSE 80
