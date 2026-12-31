package conf

import "github.com/spf13/viper"

type Config struct{ DSN, HTTPAddr, GRPCAddr string }

func Load() Config {
	v := viper.New()
	v.SetEnvPrefix("SCHOOL")
	v.AutomaticEnv()
	v.SetDefault("HTTP_ADDR", ":8080")
	v.SetDefault("GRPC_ADDR", ":9090")
	return Config{DSN: v.GetString("DB_DSN"), HTTPAddr: v.GetString("HTTP_ADDR"), GRPCAddr: v.GetString("GRPC_ADDR")}
}
