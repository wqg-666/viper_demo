package main

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/fsnotify/fsnotify"
	"github.com/gin-gonic/gin"
	"github.com/rogpeppe/go-internal/cache"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v2"
)

// 自定义 Flag 接口,为了实现 Viper 要求的 FlagValue 接口。就是自己定义一种命令行参数，让 Viper 能够识别它。
type myFlag struct{}
type myFlagSet struct {
	flags []myFlag
}

// 判断参数是否发生变化
func (f myFlag) HasChanged() bool { return false }

// 获取参数名称
func (f myFlag) Name() string { return "my-flag-name" }

// 获取参数值
func (f myFlag) ValueString() string { return "my-flag-value" }

// 获取参数类型
func (f myFlag) ValueType() string { return "string" }

var fSet = myFlagSet{
	flags: []myFlag{myFlag{}, myFlag{}},
}

// 遍历所有 Flag
func (f myFlagSet) VisitAll(fn func(viper.FlagValue)) {
	for _, flag := range f.flags {
		fn(flag)
	}
}

func NewCache(cfg *viper.Viper) *cache.Cache {
	cache := &cache.Cache{}
	err := cfg.Unmarshal(cache)
	//Unmarshal() 会把 Viper 中的配置映射到结构体字段。
	//例如，传入 cfg1 时，相当于：
	//cache.MaxItems = 100
	//cache.ItemSize = 64
	if err != nil {
		panic(err)
	}
	return cache
}

// 序列化成字符串
func yamlStringSettings() string {
	c := viper.AllSettings()
	bs, err := yaml.Marshal(c) //序列化，Go数据 → YAML字节切片
	if err != nil {
		log.Fatalf("unable to marshal config to YAML: %v", err)
	}
	return string(bs)
}

// 教你如何让 Go 程序从不同地方读取配置、修改配置、监听配置变化，以及把配置转换成 Go 结构体。
//Viper 帮我们解决的核心问题是：
//- 从 YAML、JSON 等配置文件读取配置。
//- 从环境变量读取配置。
//- 从命令行参数读取配置。
//- 设置配置默认值。
//- 修改和写入配置。
//- 监听配置文件变化。
//- 将配置映射到 Go 结构体。

func main() {
	//给某个配置项设置默认值，fileDir="./"
	//注意：默认值的优先级低于配置文件中的值。
	//假设配置文件中有： fileDir: "D:/test" 那么获取时就会得到:D:/test 而不是 "./"。
	viper.SetDefault("fileDir", "./")

	//指定配置文件名称
	viper.SetConfigName("config") //告诉 Viper，要寻找的配置文件名称是 config.
	//指定配置文件类型
	viper.SetConfigType("yaml") // 告诉 Viper：配置文件使用 YAML 格式.
	//即viper.SetConfigFile("config.yaml")
	//添加配置文件的搜索目录。
	viper.AddConfigPath("/etc/appname/")  // 在/etc/appname/这个目录下寻找配置文件。
	viper.AddConfigPath("$HOME/.appname") //$HOME 表示用户主目录。
	viper.AddConfigPath(".")              // 这里的 . 表示当前工作目录。
	//按照前面设置的文件名称、文件类型和搜索路径，寻找并读取配置文件
	err := viper.ReadInConfig()
	if err != nil { // 处理读取配置文件的错误
		panic(fmt.Errorf("Fatal error config file: %s \n", err))
	}

	//写入配置文件：带Safe的不覆盖，文件已存在就报错；不带Safe的直接覆盖。
	viper.WriteConfig()                                  // 将当前配置写入“viper.AddConfigPath()”和“viper.SetConfigName”设置的预定义路径
	viper.SafeWriteConfig()                              //将当前的viper配置写入预定义的路径。如果没有预定义的路径，则报错。如果存在，将不会覆盖当前的配置文件
	viper.WriteConfigAs("/path/to/my/.config")           //将当前的viper配置写入给定的文件路径。将覆盖给定的文件(如果它存在的话)。
	viper.SafeWriteConfigAs("/path/to/my/.config")       // 因为该配置文件写入过，所以会报错。将当前的viper配置写入给定的文件路径。不会覆盖给定的文件(如果它存在的话)。
	viper.SafeWriteConfigAs("/path/to/my/.other_config") //如果 other_config.yaml 不存在，就会创建并写入配置。

	//实时监控配置文件的变化
	viper.WatchConfig()
	//配置文件发生变更之后会调用的回调函数
	//这里的 fsnotify.Event 是一个事件类型，来自 fsnotify 库。它用来描述文件发生了什么变化。
	viper.OnConfigChange(func(e fsnotify.Event) {
		//e.Name 表示发生变化的文件名称或路径。
		fmt.Println("Config file changed:", e.Name)
	})

	r := gin.Default()
	r.GET("/version", func(c *gin.Context) {
		c.String(http.StatusOK, viper.GetString("version"))
	})
	r.Run()

	//从io.Reader读取配置
	//Viper预先定义了许多配置源，如文件、环境变量、标志和远程K/V存储，但你不受其约束。你还可以实现自己所需的配置 源并将其提供给viper。
	viper.SetConfigType("yaml") // 或者 viper.SetConfigType("YAML")
	//告诉 Viper，接下来读取的配置内容是 YAML 格式。
	//yamlExample
	//|
	//v
	//bytes.NewBuffer()
	//|
	//v
	//得到 io.Reader
	//|
	//v
	//viper.ReadConfig()
	//|
	//v
	//解析 YAML 配置
	//|
	//v
	//保存到 Viper 内部
	//定义 YAML 配置内容
	var yamlExample = []byte(`
	Hacker: true
	name: steve
	hobbies:
	- skateboarding
	- snowboarding
	- go
	clothing:
  	jacket: leather
  	trousers: denim
	age: 35
	eyes : brown
	beard: true
	`)
	//它负责读取并解析配置。
	//bytes.NewBuffer(yamlExample) 作用是把字节切片包装成一个 io.Reader。
	viper.ReadConfig(bytes.NewBuffer(yamlExample))

	//根据配置项的名称获取对应的值
	viper.Get("name")
	//viper设置的优先级
	//Set() 显式设置
	//    ↓
	//命令行参数
	//    ↓
	//环境变量
	//    ↓
	//配置文件
	//    ↓
	//默认值
	//这里的 Set() 表示：在 Viper 内部设置一个配置项，或者修改已有配置项的值。
	viper.Set("Verbose", true) //设置Verbose=true
	LogFile := "./app.log"
	viper.Set("LogFile", LogFile) //设置LogFile = "./app.log"

	//注册和使用别名
	viper.RegisterAlias("loud", "Verbose") // 给 Verbose 注册一个别名 loud。它们指向的是同一个配置项。
	viper.Set("verbose", true)
	viper.Set("loud", true)
	viper.GetBool("loud")    // true
	viper.GetBool("verbose") // true

	//读取操作系统的环境变量
	viper.SetEnvPrefix("spf") //设置环境变量前缀,Viper默认会将环境变量名称转换为大写。
	viper.BindEnv("id")       //绑定环境编辑,将配置项 id 和环境变量绑定。
	//Viper 最终读取的是： SPF_ID。它的组成方式是:环境变量前缀 + "_" + 配置项名称,
	//设置操作系统环境变量,这里设置的是当前进程的环境变量
	os.Setenv("SPF_ID", "13")
	//使用 Viper 获取环境变量
	id := viper.GetString("id")
	fmt.Printf("id: %s\n", id) //13

	//读取命令行参数
	//定义命令行参数
	pflag.Int("flagname", 1234, "help message for flagname")
	//pflag.Int(参数名称, 默认值, 帮助信息)
	//解析命令行参数,解析程序启动时传入的命令行参数。
	pflag.Parse()

	//将命令行参数绑定到Viper
	//前面我们使用:pflag.Int(...) 定义了命令行参数。但是，Viper并不知道这些命令行参数。
	//CommandLine表示 pflag 默认的命令行参数集合。绑定之后，Viper 就可以读取这些参数了
	viper.BindPFlags(pflag.CommandLine)
	//获取参数,通过 Viper 获取名为 flagname 的配置值。
	i := viper.Get("flagname")
	fmt.Printf("flagname: %s\n", i)

	//flag接口y

	//绑定单个FlagValue
	//将一个自定义 Flag 绑定到 Viper。
	//"my-flag-name" Viper 中对应的配置键 myFlag{}自定义的 Flag 对象
	viper.BindFlagValue("my-flag-name", myFlag{})

	// 绑定一组FlagValueSet
	//将一组自定义 Flag 绑定到 Viper。
	viper.BindFlagValues(fSet)

	//从远程配置中心读取配置
	//添加远程配置提供者,远程配置类型, 远程服务器地址, 配置文件路径
	viper.AddRemoteProvider(
		"etcd",
		"http://127.0.0.1:4001",
		"/config/hugo.json", //表示配置在远程配置中心中的存储路径（Key）
	)
	viper.SetConfigType("json") //指定配置格式
	//读取远程配置,连接前面指定的远程配置中心，读取指定 Key 中保存的配置内容，并解析到 Viper 中。
	viper.ReadRemoteConfig()

	//访问嵌套的值
	viper.GetString("datastore.metric.host")
	//访问子树
	//app:
	//  cache1:
	//    max-items: 100
	//    item-size: 64
	//  cache2:
	//    max-items:200
	//    item-size:80
	subv := viper.Sub("app.cache1")                //获取cache1下包含的值
	fmt.Printf("cache: %+v\n", subv.AllSettings()) //cache: map[item-size:64 max-items:100]
	//Allsettings():获取当前 Viper 配置对象中所有的配置项，并以 map[string]any 的形式返回。
	cfg1 := viper.Sub("app.cache1") //获取cache1下包含的值
	//基于cfg1格式的配置信息创建缓存
	cache1 := NewCache(cfg1)
	cfg2 := viper.Sub("app.cache2")
	cache2 := NewCache(cfg2)
	fmt.Printf("cache1: %v\n", cache1) //cache1: &{100 64}
	fmt.Printf("cache2: %v\n", cache2) //cache2: &{200 80}

	//config 结构体，用来接收配置文件中的数据
	type config struct {
		Port    int
		Name    string
		PathMap string `mapstructure:"path_map"` //mapstructure:"path_map" 是一个结构体标签。
		//它告诉 Viper:配置文件中的 path_map 对应结构体中的 PathMap 字段。
	}
	var C config
	//反序列化,将配置文件中的内容解析到 Go 结构体中（Unmarshal）。
	viper.Unmarshal(&C)
	//想解析那些键中本身就包含.（默认的键分割符）的配置，需要修改分隔符
	//viper.NewWithOptions()：创建一个新的 Viper 实例，并允许配置选项
	//viper.KeyDelimiter("::")：将键的分隔符从默认的 . 修改为 ::。
	//. 表示访问嵌套配置。 修改分隔符后，可以使用 :: 作为分隔符，避免配置键本身包含 . 时产生歧义
	v := viper.NewWithOptions(viper.KeyDelimiter("::"))
	//SetDefault() 的作用是设置配置项的默认值
	v.SetDefault("chart::values", map[string]interface{}{
		"ingress": map[string]interface{}{
			"annotations": map[string]interface{}{
				"traefik.frontend.rule.type": "PathPrefix",
			},
		},
	})
	//chart:
	//  values:
	//    ingress:
	//      annotations:
	//        traefik.frontend.rule.type: PathPrefix
	//嵌套结构体
	type config2 struct {
		Chart struct {
			Values map[string]interface{}
		}
	}
	var C2 config2
	//把 Viper 中的配置解析到 C2 结构体中。
	v.Unmarshal(&C2)
	fmt.Println(C2.Chart.Values)
	ingress := C2.Chart.Values["ingress"].(map[string]interface{})
	annotations := ingress["annotations"].(map[string]interface{})
	fmt.Println(annotations["traefik.frontend.rule.type"])

	//使用 mapstructure:",squash"，squash的作用是让嵌入结构体中的字段直接映射到外层结构体。
	//- Module：一个匿名结构体字段，里面有 Enabled。
	//- moduleConfig：匿名嵌入的结构体，并且使用了 squash 标签。
	//注意：moduleConfig 没有写字段名，而是直接写类型名，这就是 Go 的匿名嵌入。
	type moduleConfig struct {
		Token string
	}
	type config3 struct {
		Module struct {
			Enabled bool
		}
		moduleConfig `mapstructure:",squash"` //就是字段名留空，使用 squash 选项。
	}
	//mapstructure:"字段名,选项"，这里字段名留空，使用 Go 结构体字段名的默认映射规则
	//逗号前面是字段名，逗号后面是选项。
	var C3 config3
	viper.Unmarshal(&C3)
	fmt.Println(C3.Module.Enabled)
	fmt.Println(C3.Token)
}
