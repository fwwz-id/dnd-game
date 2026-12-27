FROM node:22-slim AS web
WORKDIR /app
COPY web/package*.json web/
RUN npm --prefix web ci --ignore-scripts
COPY . .
RUN npm --prefix web run build

FROM node:22-slim
WORKDIR /app
COPY package*.json ./
RUN npm ci --omit=dev
COPY . .
COPY --from=web /app/web/dist web/dist
ENV DB_FILE=/data/game.db PORT=3000
RUN mkdir /data && chown node /data
USER node
VOLUME /data
EXPOSE 3000
CMD ["npm", "start"]
