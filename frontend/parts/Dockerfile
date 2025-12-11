# Stage 1: Build
FROM node:20-alpine AS build

WORKDIR /app

COPY package*.json ./
RUN npm ci

COPY . .
RUN npm run build

# Stage 2: Production (ЧИСТЫЙ контейнер)
FROM node:20-alpine

WORKDIR /serve

# Устанавливаем зеркало и serve
RUN npm config set registry https://npm-mirror.gitverse.ru && \
    npm install -g serve

# Копируй ТОЛЬКО build директорию из первого stage
COPY --from=build /app/build /serve

EXPOSE 3000

CMD ["serve", "-s", "/serve", "-l", "3000"]
