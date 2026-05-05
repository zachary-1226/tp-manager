# 使用官方轻量级 Go 镜像作为基础镜像
FROM golang:1.16-alpine

# 安装必要的系统级依赖
RUN apk add --no-cache git gcc musl-dev

# 全局设定工作目录
WORKDIR /app

# 拷贝当前目录下的所有文件到容器
COPY . .

# 安装项目依赖
RUN go mod download

# 编译示例程序
RUN go build -o tp-manager-test examples/usage.go

# 设定启动命令
CMD ["./tp-manager-test"]
