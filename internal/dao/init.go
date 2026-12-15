package dao

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"gorm.io/gorm/logger"

	"github.com/comozen/SubHUB/pkg"

	"github.com/comozen/SubHUB/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// GetDb 获取数据库实例
func GetDb() *gorm.DB {
	if db == nil {
		once.Do(func() {
			err := InitDb()
			if err != nil {
				panic(err)
			}
		})
	}
	return db
}

// DeleteDbFile 删除 Db 文件
func DeleteDbFile() error {

	if db != nil {
		sqlDB, err := db.DB()
		if err != nil {
			return err
		}
		err = sqlDB.Close()
		if err != nil {
			return err
		}
	}

	// 这里需要考虑是 Windows 的时候就是在本程序的允许目录下新建数据库即可
	// 如果是 Linux 则在 /config 目录下
	nowDbFileName := getDbName()

	if pkg.IsFile(nowDbFileName) == true {
		return os.Remove(nowDbFileName)
	}
	return nil
}

// InitDb 初始化数据库
func InitDb() error {
	var err error
	// 新建数据库
	nowDbFileName := getDbName()

	dbDir := filepath.Dir(nowDbFileName)
	if pkg.IsDir(dbDir) == false {
		_ = os.MkdirAll(dbDir, os.ModePerm)
	}
	// WAL + busy_timeout：弹幕/翻译/索引等并发任务同时写库时等锁而不是直接报 database is locked
	dsn := fmt.Sprintf("file:%s?_journal_mode=WAL&_busy_timeout=5000", filepath.ToSlash(nowDbFileName))
	db, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return errors.New(fmt.Sprintf("failed to connect database, %s", err.Error()))
	}
	// 降低 gorm 的日志级别
	db.Logger = logger.Default.LogMode(logger.Silent)
	// 迁移 schema
	err = db.AutoMigrate(&models.HotFix{}, &models.SubFormatRec{},
		&models.IMDBInfo{}, &models.VideoSubInfo{},
		&models.ThirdPartSetVideoPlayedInfo{},
		&models.MediaInfo{},
		&models.LowVideoSubInfo{},
		&models.Info{},
		&models.TaskRecord{},
	)
	if err != nil {
		return errors.New(fmt.Sprintf("db AutoMigrate error, %s", err.Error()))
	}

	// 内存队列和后台协程随进程重启丢失，未完成的任务不会再有人推进，统一标记为中断
	err = db.Model(&models.TaskRecord{}).
		Where("status IN ?", []string{models.TaskStatusPending, models.TaskStatusRunning}).
		Updates(map[string]interface{}{
			"status":        models.TaskStatusFailed,
			"error_message": "服务重启，任务已中断",
		}).Error
	if err != nil {
		return errors.New(fmt.Sprintf("db reset unfinished tasks error, %s", err.Error()))
	}
	return nil

}

func getDbName() string {
	return filepath.Join(pkg.GetConfigRootDirFPath(), dbFileName)
}

var (
	db   *gorm.DB
	once sync.Once
)

const (
	dbFileName = "ChineseSubFinder-Cache.db"
)
