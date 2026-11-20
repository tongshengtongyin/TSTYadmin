package global

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	_ "github.com/go-sql-driver/mysql"
)

type dbConfig struct {
	user     string
	password string
	host     string
	port     string
	dbname   string
}

func parseDbLink(link string) (*dbConfig, error) {
	re := regexp.MustCompile(`mysql:([^:]+):([^@]+)@tcp\(([^:]+):(\d+)\)/([^?]+)`)
	matches := re.FindStringSubmatch(link)
	if len(matches) != 6 {
		return nil, fmt.Errorf("cannot parse db link: %s", link)
	}
	return &dbConfig{
		user:     matches[1],
		password: matches[2],
		host:     matches[3],
		port:     matches[4],
		dbname:   matches[5],
	}, nil
}

func initDatabase(ctx context.Context) {
	link := g.Cfg().MustGet(ctx, "database.default.link").String()
	if link == "" {
		g.Log().Warning(ctx, "database link not configured, skip auto init")
		return
	}

	cfg, err := parseDbLink(link)
	if err != nil {
		g.Log().Warningf(ctx, "parse db link failed: %v, skip auto init", err)
		return
	}

	dsnWithoutDb := fmt.Sprintf("%s:%s@tcp(%s:%s)/?loc=Local&parseTime=true&multiStatements=true",
		cfg.user, cfg.password, cfg.host, cfg.port)

	conn, err := sql.Open("mysql", dsnWithoutDb)
	if err != nil {
		g.Log().Warningf(ctx, "connect mysql server failed: %v, skip auto init", err)
		return
	}
	defer conn.Close()

	createDbSQL := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci", cfg.dbname)
	if _, err := conn.Exec(createDbSQL); err != nil {
		g.Log().Warningf(ctx, "create database failed: %v, skip auto init", err)
		return
	}
	g.Log().Infof(ctx, "database `%s` ready", cfg.dbname)

	dsnWithDb := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?loc=Local&parseTime=true&multiStatements=true",
		cfg.user, cfg.password, cfg.host, cfg.port, cfg.dbname)

	dbConn, err := sql.Open("mysql", dsnWithDb)
	if err != nil {
		g.Log().Warningf(ctx, "connect database failed: %v, skip auto init", err)
		return
	}
	defer dbConn.Close()

	var tableName string
	err = dbConn.QueryRow("SELECT TABLE_NAME FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? AND TABLE_NAME = 'xy_admin_user' LIMIT 1", cfg.dbname).Scan(&tableName)
	if err == sql.ErrNoRows {
		g.Log().Info(ctx, "core tables not found, executing mysql_install.sql...")
		if err := executeSQLFile(dbConn, findSQLFile("mysql_install.sql")); err != nil {
			g.Log().Warningf(ctx, "execute mysql_install.sql failed: %v", err)
		} else {
			g.Log().Info(ctx, "mysql_install.sql executed successfully")
		}
	} else if err != nil {
		g.Log().Warningf(ctx, "check core tables failed: %v", err)
	} else {
		g.Log().Info(ctx, "core tables already exist")
	}

	err = dbConn.QueryRow("SELECT TABLE_NAME FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? AND TABLE_NAME = 'xy_school_info' LIMIT 1", cfg.dbname).Scan(&tableName)
	if err == sql.ErrNoRows {
		g.Log().Info(ctx, "business tables not found, executing tsty_migrate.sql...")
		if err := executeSQLFile(dbConn, findSQLFile("tsty_migrate.sql")); err != nil {
			g.Log().Warningf(ctx, "execute tsty_migrate.sql failed: %v", err)
		} else {
			g.Log().Info(ctx, "tsty_migrate.sql executed successfully")
		}
	} else if err != nil {
		g.Log().Warningf(ctx, "check business tables failed: %v", err)
	} else {
		g.Log().Info(ctx, "business tables already exist")
	}
}

func findSQLFile(filename string) string {
	candidates := []string{
		filepath.Join("..", filename),
		filepath.Join("cmd_tools", "migrate", filename),
		filepath.Join("..", "server", "cmd_tools", "migrate", filename),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	abs, _ := filepath.Abs(filepath.Join("..", filename))
	if _, err := os.Stat(abs); err == nil {
		return abs
	}
	absMigrate, _ := filepath.Abs(filepath.Join("cmd_tools", "migrate", filename))
	if _, err := os.Stat(absMigrate); err == nil {
		return absMigrate
	}
	return ""
}

func executeSQLFile(db *sql.DB, sqlPath string) error {
	if sqlPath == "" {
		return fmt.Errorf("SQL file not found")
	}
	content, err := os.ReadFile(sqlPath)
	if err != nil {
		return fmt.Errorf("read SQL file %s: %w", sqlPath, err)
	}

	sqlContent := string(content)
	sqlContent = strings.ReplaceAll(sqlContent, "xygonew", "")

	stmts := splitSQLStatements(sqlContent)
	for _, stmt := range stmts {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			if !strings.Contains(err.Error(), "already exists") && !strings.Contains(err.Error(), "Duplicate") {
				g.Log().Warningf(nil, "SQL exec warning: %v, stmt: %.80s", err, stmt)
			}
		}
	}
	return nil
}

func splitSQLStatements(sqlText string) []string {
	var statements []string
	var buf strings.Builder
	inSingleQuote := false
	inDoubleQuote := false
	inBacktick := false

	for i := 0; i < len(sqlText); i++ {
		ch := sqlText[i]

		if ch == '\'' && !inDoubleQuote && !inBacktick {
			inSingleQuote = !inSingleQuote
		} else if ch == '"' && !inSingleQuote && !inBacktick {
			inDoubleQuote = !inDoubleQuote
		} else if ch == '`' && !inSingleQuote && !inDoubleQuote {
			inBacktick = !inBacktick
		}

		if ch == '-' && i+1 < len(sqlText) && sqlText[i+1] == '-' && !inSingleQuote && !inDoubleQuote && !inBacktick {
			for i < len(sqlText) && sqlText[i] != '\n' {
				i++
			}
			continue
		}

		if ch == ';' && !inSingleQuote && !inDoubleQuote && !inBacktick {
			statements = append(statements, buf.String())
			buf.Reset()
			continue
		}

		buf.WriteByte(ch)
	}

	if buf.Len() > 0 {
		statements = append(statements, buf.String())
	}

	return statements
}
