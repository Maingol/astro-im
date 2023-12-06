package config

type CToml struct {
	Domain DomainConf
	Mysql  map[string]MysqlConf
	Redis  map[string]RedisConf
}

// 服务配置
type DomainConf struct {
	Mode         string `yaml:"mode" toml:"mode"` // debug/test/release
	HttpAddr     string `yaml:"http_addr" toml:"http_addr"`
	WsAddr       string `yaml:"ws_addr" toml:"ws_addr"`
	Timezone     string `yaml:"timezone" toml:"timezone"` // 时区格式：UTC、PRC、Asia/Calcutta 、Asia/Kolkata
	Domain       string `yaml:"domain" toml:"domain"`
	SwagIP       string `yaml:"swag_ip" toml:"swag_ip"`
	HttpsMode    bool   `toml:"https_mode"`
	HttpsPem     string `toml:"https_pem"`
	HttpsKey     string `toml:"https_key"`
	LogToConsole bool   `toml:"log_to_console"`
}

type MysqlConf struct {
	Host        string `yaml:"host" toml:"host"`
	Db          string `yaml:"db" toml:"db"`
	User        string `yaml:"user" toml:"user"`
	Pwd         string `yaml:"pwd" toml:"pwd"`
	Port        string `yaml:"port" toml:"port"`
	Charset     string `yaml:"charset" toml:"charset"`
	MaxOpenCons int    `yaml:"max_open_cons" toml:"max_open_cons"`
	MaxIdleCons int    `yaml:"max_idle_cons" toml:"max_idle_cons"`
	Debug       bool   `yaml:"debug" toml:"debug"`
}

type RedisConf struct {
	Host      string `yaml:"host" toml:"host"`
	Port      string `yaml:"port" toml:"port"`
	Password  string `yaml:"password" toml:"password"`
	DefaultDb int    `yaml:"default_db" toml:"default_db"`

	// 连接建立超时时间，默认5秒
	DialTimeoutSecond int `yaml:"dial_timeout_second" toml:"dial_timeout_second"`
	// 读超时，默认3秒， -1表示取消读超时
	ReadTimeoutSecond int `yaml:"read_timeout_second" toml:"read_timeout_second"`
	// 写超时，默认等于读超时
	WriteTimeoutSecond int `yaml:"write_timeout_second" toml:"write_timeout_second"`
	// 当所有连接都处在繁忙状态时，客户端等待可用连接的最大等待时长，默认为读超时+1秒。
	PoolTimeoutSecond int `yaml:"pool_timeout_second" toml:"pool_timeout_second"`

	// 连接池最大socket连接数，默认为4倍CPU数
	PoolSize int `yaml:"pool_size" toml:"pool_size"`
	// 在启动阶段创建指定数量的Idle连接，并长期维持idle状态的连接数不少于指定数量
	MinIdleConn int `yaml:"min_idle_conn" toml:"min_idle_conn"`
	// 命令执行失败时，最多重试多少次，默认为0即不重试
	MaxRetries int `yaml:"max_retries" toml:"max_retries"`
}
