package common

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

// GetHeader loads the headers object for the named request configuration.
func GetHeader(name string) map[string]string {
	path := filepath.Join("common", "headers", name+"_header.json")
	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("读取请求头文件 %s 失败: %v", path, err)
		return nil
	}

	var config struct {
		Headers map[string]string `json:"headers"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		log.Printf("解析请求头文件 %s 失败: %v", path, err)
		return nil
	}
	if config.Headers == nil {
		log.Printf("请求头文件 %s 缺少 headers 对象", path)
		return nil
	}
	return config.Headers
}
