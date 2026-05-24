package main

import (
	"LibraryManagementSystem/core/captcha"
	"LibraryManagementSystem/core/conf"
	"LibraryManagementSystem/core/hash"
	"LibraryManagementSystem/core/httpserv"
	"LibraryManagementSystem/core/jwt"
	"LibraryManagementSystem/core/log"
	"LibraryManagementSystem/core/repository"
	"LibraryManagementSystem/core/validate"
)

func init() {
	if err := conf.Init(); err != nil {
		panic(err)
	}

	if err := log.Init(); err != nil {
		panic(err)
	}

	log.StdLogger().Infof("配置文件加载成功")
	log.StdLogger().Infof("日志初始化成功")

	if err := repository.Init(); err != nil {
		panic(err)
	}

	log.StdLogger().Infof("数据库连接成功")

	if err := captcha.Init(); err != nil {
		panic(err)
	}

	log.StdLogger().Infof("验证码初始化成功")

	if err := hash.Init(); err != nil {
		panic(err)
	}

	log.StdLogger().Infof("密码哈希初始化成功")

	if err := jwt.Init(); err != nil {
		panic(err)
	}

	log.StdLogger().Infof("JWT 初始化成功")

	if err := validate.Init(); err != nil {
		panic(err)
	}

	log.StdLogger().Infof("验证器初始化成功")

	if err := httpserv.Init(); err != nil {
		panic(err)
	}

	log.StdLogger().Infof("HTTP 服务初始化成功")
}
