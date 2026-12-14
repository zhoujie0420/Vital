# 构建阶段
FROM node:20-alpine AS builder

WORKDIR /app

ENV NODE_OPTIONS=--max_old_space_size=4096

ARG NPM_REGISTRY=https://registry.npmmirror.com

COPY package.json package-lock.json ./
RUN npm ci --registry=${NPM_REGISTRY} --legacy-peer-deps

COPY . .
RUN npm run build:h5

# 生产阶段
FROM nginx:alpine

COPY --from=builder /app/dist/build/h5 /usr/share/nginx/html
COPY nginx.conf /etc/nginx/nginx.conf

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
