# 阶段一：构建
FROM golang:alpine AS builder

# 设置环境变量
ENV GO111MODULE=on \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

WORKDIR /build

# 复制依赖文件并下载
COPY go.mod .
# 如果有 go.sum 也要复制
# COPY go.sum . 
RUN go mod download

# 复制源码并编译
COPY . .
RUN go build -o app .

# 阶段二：运行 (使用极小的 alpine 镜像)
FROM alpine:latest

WORKDIR /root/

# 从构建阶段复制二进制文件
COPY --from=builder /build/app .

# 暴露端口 (容器内部端口)
EXPOSE 8080

# 运行
CMD ["./app"]