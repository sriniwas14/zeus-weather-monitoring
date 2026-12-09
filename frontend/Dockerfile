FROM node:22-bookworm-slim AS dev

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

EXPOSE 5173

CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]

FROM dev AS builder

ARG VITE_API_URL=http://localhost:8080
ARG VITE_CARTO_API_KEY=
ENV VITE_API_URL=${VITE_API_URL}
ENV VITE_CARTO_API_KEY=${VITE_CARTO_API_KEY}

COPY . .
RUN npm run build

FROM nginx:1.27-alpine AS prod

COPY --from=builder /app/dist /usr/share/nginx/html
RUN printf 'server {\n  listen 80;\n  server_name _;\n  root /usr/share/nginx/html;\n  index index.html;\n  location / {\n    try_files $uri $uri/ /index.html;\n  }\n}\n' > /etc/nginx/conf.d/default.conf

EXPOSE 80
HEALTHCHECK --interval=15s --timeout=3s --retries=3 CMD wget -qO- http://127.0.0.1/ >/dev/null 2>&1 || exit 1
