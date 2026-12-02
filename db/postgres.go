package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/1440603524/setline-api/constant"
)

const databaseStartupTimeout = 5 * time.Second

func Open(databaseURL string) (*gorm.DB, func() error, error) {
	databaseURL = strings.TrimSpace(databaseURL)
	if databaseURL == "" {
		return nil, nil, errors.New(constant.EnvDatabaseURL + " 未配置")
	}

	config, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		return nil, nil, errors.New(constant.EnvDatabaseURL + " 无效")
	}
	config.DefaultQueryExecMode = pgx.QueryExecModeExec
	if config.ConnectTimeout <= 0 || config.ConnectTimeout > databaseStartupTimeout {
		config.ConnectTimeout = databaseStartupTimeout
	}

	pool := stdlib.OpenDB(*config)
	pool.SetMaxOpenConns(4)
	pool.SetMaxIdleConns(2)
	pool.SetConnMaxIdleTime(2 * time.Minute)
	pool.SetConnMaxLifetime(10 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), databaseStartupTimeout)
	defer cancel()
	if err := pool.PingContext(ctx); err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("连接 PostgreSQL 失败：%w", err)
	}

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: pool}), &gorm.Config{
		DisableAutomaticPing: true,
		QueryFields:          true,
		Logger:               logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("初始化 GORM 失败：%w", err)
	}
	return db, pool.Close, nil
}
