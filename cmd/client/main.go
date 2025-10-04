package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"pmap"
	"strconv"
	"strings"
	"time"

	"golang.org/x/exp/rand"
)

func main() {
	rand.Seed(uint64(time.Now().UnixNano()))

	// 原有的命令行参数处理
	var server string
	var key string
	var mappings string

	flag.StringVar(&server, "server", "", "Server address (host:port)")
	flag.StringVar(&key, "key", "helloworld", "Authentication key")
	flag.StringVar(&mappings, "map", "", "Port mappings in format: local_port:remote_port[,local_port:remote_port]")
	flag.Parse()

	// 如果命令行未指定服务器地址,尝试从环境变量读取
	if server == "" {
		server = os.Getenv("PORTS_SERVER")
	}

	// 验证服务器地址不能为空
	if server == "" {
		log.Fatal("必须使用 -server 参数或设置 PORTS_SERVER 环境变量指定服务器地址")
	}

	// 检查服务器地址是否包含端口,如果不包含则默认使用 8808
	if !strings.Contains(server, ":") {
		server = server + ":8808"
	}

	// 检查是否是简单命令模式
	if len(os.Args) == 2 && mappings == "" {
		localPort, err := strconv.Atoi(os.Args[1])
		if err == nil {
			mappings = fmt.Sprintf("%d:%d", localPort, uint16(rand.Intn(65535-1)+1))
		} else {
			log.Fatal("请使用 -map 参数指定端口映射")
		}
	}

	config := &pmap.ClientConfig{
		Key:    key,
		Server: server,
		Map:    make([]pmap.ClientMapConfig, 0),
	}

	// 解析端口映射
	pairs := strings.Split(mappings, ",")
	for _, pair := range pairs {
		parts := strings.Split(pair, ":")
		var localPort, remotePort uint

		if len(parts) == 1 {
			// 如果只指定了端口号,本地和远程使用相同端口
			_, err := fmt.Sscanf(parts[0], "%d", &localPort)
			if err != nil {
				log.Fatalf("端口无效: %s", parts[0])
			}
			remotePort = localPort
		} else if len(parts) == 2 {
			// 标准格式: local_port:remote_port
			_, err := fmt.Sscanf(parts[0], "%d", &localPort)
			if err != nil {
				log.Fatalf("本地端口无效: %s", parts[0])
			}
			_, err = fmt.Sscanf(parts[1], "%d", &remotePort)
			if err != nil {
				log.Fatalf("远程端口无效: %s", parts[1])
			}
		} else {
			log.Fatalf("端口映射格式无效: %s", pair)
		}

		config.Map = append(config.Map, pmap.ClientMapConfig{
			Inner: fmt.Sprintf("127.0.0.1:%d", localPort),
			Outer: uint16(remotePort),
		})
	}

	log.Printf("正在连接服务器 %s...", server)
	for _, m := range config.Map {
		log.Printf("正在将本地端口 %s 映射到远程端口 %d", m.Inner, m.Outer)
	}

	pmap.DoClient(config)
}
