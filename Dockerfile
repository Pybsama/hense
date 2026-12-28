FROM node:24-alpine
RUN apk add --no-cache ffmpeg
USER node
WORKDIR /srv
