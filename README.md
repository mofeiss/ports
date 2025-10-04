# Ports - 简单易用的端口映射工具

> 本项目 Fork 自 [pysrc/portmap](https://github.com/pysrc/portmap),感谢原作者的优秀工作!

一个用 Go 语言编写的轻量级端口映射/内网穿透工具,支持将本地端口通过服务器暴露到公网。

## ✨ 特性

- 🔒 **安全加密**: 所有数据传输使用 AES-CTR 加密
- 🚀 **简单易用**: 支持多种简化命令格式
- 🔄 **自动重连**: 断线后自动重连,无需人工干预
- 🌍 **跨平台**: 支持 Mac/Linux/Windows 多平台
- ⚡ **轻量高效**: 基于 Go 语言,占用资源少

## 📦 快速开始

### 下载

从 [Releases](../../releases) 页面下载对应平台的可执行文件。

### 使用方法

#### 1. 启动服务端

```bash
# 默认配置:端口 8808,密码 helloworld
./ports-server
```

#### 2. 启动客户端

客户端支持多种简化用法:

```bash
# 基础用法:映射本地端口 1231 到远程端口 1231
./ports-client -server 服务器地址 -map 1231

# 完整格式:指定所有参数
./ports-client -server 服务器地址:8808 -key helloworld -map 本地端口:远程端口

# 多端口映射
./ports-client -server 服务器地址 -map 8080,9000,3000

# 不同端口映射
./ports-client -server 服务器地址 -map 8080:9000,3000:4000

# 使用环境变量设置服务器地址
export PORTS_SERVER=服务器地址:8808
./ports-client -map 8080
```

## 📖 使用示例

### 示例 1: 暴露本地 Web 服务

假设你本地有个 Web 服务运行在 8080 端口:

```bash
# 将本地 8080 端口映射到服务器的 8080 端口
./ports-client -server example.com -map 8080

# 输出示例:
# 2025/10/04 11:33:12 Certification successful
# 2025/10/04 11:33:12 127.0.0.1:8080->:8080
# 2025/10/04 11:33:12 远程地址: example.com:8080
```

现在可以通过 `http://example.com:8080` 访问你的本地服务!

### 示例 2: 映射多个端口

```bash
# 同时映射多个端口
./ports-client -server example.com -map 8080,3306,6379

# 会映射:
# 本地 8080 -> 远程 8080
# 本地 3306 -> 远程 3306
# 本地 6379 -> 远程 6379
```

### 示例 3: 使用自定义端口映射

```bash
# 本地 8080 映射到远程 9000
./ports-client -server example.com -map 8080:9000
```

## 🔧 参数说明

### 服务端参数

服务端配置在 `cmd/server/main.go` 中硬编码:

- **Key**: `helloworld` (认证密码)
- **Port**: `8808` (控制端口)
- **LimitPort**: `1-65535` (允许的端口范围)

### 客户端参数

| 参数 | 说明 | 默认值 | 示例 |
|------|------|--------|------|
| `-server` | 服务器地址 | 环境变量 `PORTS_SERVER` 或必须指定 | `-server example.com:8808` |
| `-key` | 认证密钥 | `helloworld` | `-key mypassword` |
| `-map` | 端口映射 | 无 | `-map 8080` 或 `-map 8080:9000` |

### 环境变量

| 变量 | 说明 | 示例 |
|------|------|------|
| `PORTS_SERVER` | 服务器地址(命令行参数优先) | `export PORTS_SERVER=example.com:8808` |

### 简化规则

1. **省略端口号**: `-server example.com` 自动使用默认端口 `8808`
2. **相同端口映射**: `-map 8080` 等同于 `-map 8080:8080`
3. **多端口映射**: 使用逗号分隔,如 `-map 8080,9000,3000`
4. **环境变量**: 设置 `PORTS_SERVER` 后可省略 `-server` 参数

## 🛠️ 从源码构建

### 前置要求

- Go 1.22.0 或更高版本

### 构建步骤

```bash
# 克隆仓库
git clone https://github.com/你的用户名/ports.git
cd ports

# 构建所有平台版本
./build.sh

# 或单独构建当前平台
go build -o ports-server ./cmd/server
go build -o ports-client ./cmd/client
```

构建产物将输出到 `build/` 目录。

## 🔐 安全性

- 所有客户端和服务端之间的通信都经过 **AES-CTR 加密**
- 使用认证密钥(`key`)进行身份验证
- 建议在生产环境修改默认密钥

### 修改默认密钥

编辑 `cmd/server/main.go`:

```go
config := &pmap.ServerConfig{
    Key:  "your-secure-password",  // 修改此处
    Port: 8808,
    // ...
}
```

## 🤝 贡献

欢迎提交 Issue 和 Pull Request!

## 📄 许可证

本项目基于原项目许可证开源。

## 🙏 致谢

本项目 Fork 自 [pysrc/portmap](https://github.com/pysrc/portmap),感谢原作者 [@pysrc](https://github.com/pysrc) 的优秀工作!

## 📮 联系方式

如有问题或建议,欢迎通过 [Issues](../../issues) 反馈。
