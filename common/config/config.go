package config

import (
	//"io/ioutil"
	"gopkg.in/yaml.v3"
	"os"
)

// 总配文件
type config struct {
	Server        server        `yaml:"server"`
	Db            db            `yaml:"db"`
	Redis         redis         `yaml:"redis"`
	ImageSettings imageSettings `yaml:"imageSettings"`
	Log           log           `yaml:"log"`
}

type server struct {
	Address string `yaml:"address"`
	Model   string `yaml:"model"`
}

// 数据库配置
type db struct {
	Dialect  string `yaml:"dialect"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Db       string `yaml:"db"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Charset  string `yaml:"charset"`
	MaxIdle  int    `yaml:"maxIdle"`
	MaxOpen  int    `yaml:"maxOpen"`
}

// redis配置
type redis struct {
	Address  string `yaml:"address"`
	Password string `yaml:"password"`
}

// imageSettings图片上传
type imageSettings struct {
	UploadDir string `yaml:"UploadDir"`
	ImageHost string `yaml:"imageHost"`
}

// log日志配置
type log struct {
	Path  string `yaml:"path"`
	Name  string `yaml:"name"`
	Model string `yaml:"model"`
}

var Config *config

func init() {
	// 用 os.ReadFile 替代 ioutil.ReadFile（Go 1.16+ 推荐）
	yamlFile, err := os.ReadFile("./config.yaml")
	if err != nil {
		panic("无法读取配置文件: " + err.Error())
	}

	// 注意：Config 必须指向一个实际的结构体实例！
	// 原代码中 Config 是 nil 指针，直接 Unmarshal 会 panic！
	cfg := &config{}
	//把数据写入cfg中
	err = yaml.Unmarshal(yamlFile, cfg)
	if err != nil {
		panic("YAML 解析失败: " + err.Error())
	}

	Config = cfg // 赋值给全局变量
}
