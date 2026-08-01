# SuccuCare 后端镜像
# 使用已在本地缓存的 golang:1.21 作为构建与运行基础，避免额外拉取
FROM golang:1.21

WORKDIR /app

# 国内代理，构建更稳定；纯 Go 依赖，关闭 CGO 生成静态二进制
ENV GOPROXY=https://goproxy.cn,direct \
    GOFLAGS=-mod=mod \
    CGO_ENABLED=0

# 先拷贝依赖清单并下载，利用构建缓存
COPY go.mod go.sum ./
RUN go mod download

# 拷贝源码并编译
COPY . .
RUN go build -o /usr/local/bin/server ./cmd/server

EXPOSE 8080
CMD ["server"]
