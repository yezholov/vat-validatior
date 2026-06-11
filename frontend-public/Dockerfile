# Stage 1: Build React application
FROM oven/bun:1-alpine AS builder
WORKDIR /app
# Copy package.json and bun.lockb (if exists)
COPY package.json bun.lockb* ./
RUN bun install
# Copy all code and build production version
COPY . .
RUN bun run build

# Stage 2: Light web server for serving static files
FROM oven/bun:1-alpine
WORKDIR /app

# Copy only compiled files
COPY --from=builder /app/dist ./dist

EXPOSE 3000
# Serve static files on port 3000
CMD ["bunx", "serve", "--single", "dist", "-p", "3000"]