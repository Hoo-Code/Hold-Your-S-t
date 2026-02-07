# 阶段一：构建 Vue
FROM node:lts-alpine as build-stage

WORKDIR /app

COPY package*.json ./
RUN npm install

COPY . .

# 接收构建参数 (API Key)
ARG VITE_GOOGLE_MAPS_API_KEY
ENV VITE_GOOGLE_MAPS_API_KEY=$VITE_GOOGLE_MAPS_API_KEY

# 这里的 API URL 设置为空，因为我们通过 Nginx 同域反向代理，不需要写死 http://backend...
ENV VITE_API_URL="" 

RUN npm run build

# 阶段二：使用 Nginx 服务
FROM nginx:stable-alpine as production-stage

# 复制构建好的 dist 目录
COPY --from=build-stage /app/dist /usr/share/nginx/html

# 复制自定义的 nginx 配置
COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]