package appipblacklist

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"

	"xygo/utility/cache"
)

const (
	blacklistPrefix = "xygo:app:ip:blacklist:"
	count404Prefix  = "xygo:app:ip:404:"
	count404TTL     = int64(600)
	banThreshold    = int64(3)
)

type BlacklistEntry struct {
	Ip       string `json:"ip"`
	Reason   string `json:"reason"`
	BannedAt int64  `json:"bannedAt"`
}

type sAppIpBlacklist struct{}

var instance *sAppIpBlacklist

func GetInstance() *sAppIpBlacklist {
	if instance == nil {
		instance = &sAppIpBlacklist{}
	}
	return instance
}

func (s *sAppIpBlacklist) IsBlacklisted(ctx context.Context, ip string) bool {
	if ip == "" {
		return false
	}
	fcm := cache.GetFallbackInstance()
	return fcm.HasKey(ctx, blacklistPrefix+ip)
}

func (s *sAppIpBlacklist) Record404AndCheckBan(ctx context.Context, ip string) bool {
	if ip == "" {
		return false
	}
	fcm := cache.GetFallbackInstance()
	count, err := fcm.Increment(ctx, count404Prefix+ip)
	if err != nil {
		glog.Warningf(ctx, "IP黑名单404计数失败: %v", err)
		return false
	}
	if count == 1 {
		fcm.Expire(ctx, count404Prefix+ip, count404TTL)
	}
	if count >= banThreshold {
		s.AddToBlacklist(ctx, ip, "自动封禁：频繁404")
		fcm.Delete(ctx, count404Prefix+ip)
		return true
	}
	return false
}

func (s *sAppIpBlacklist) AddToBlacklist(ctx context.Context, ip string, reason string) {
	if ip == "" {
		return
	}
	if reason == "" {
		reason = "手动添加"
	}
	entry := BlacklistEntry{
		Ip:       ip,
		Reason:   reason,
		BannedAt: time.Now().Unix(),
	}
	entryJSON, _ := json.Marshal(entry)
	fcm := cache.GetFallbackInstance()
	fcm.SetPermanent(ctx, blacklistPrefix+ip, string(entryJSON))
}

func (s *sAppIpBlacklist) RemoveFromBlacklist(ctx context.Context, ip string) bool {
	if ip == "" {
		return false
	}
	fcm := cache.GetFallbackInstance()
	if !fcm.HasKey(ctx, blacklistPrefix+ip) {
		return false
	}
	fcm.Delete(ctx, blacklistPrefix+ip)
	return true
}

func (s *sAppIpBlacklist) GetAllBlacklistedIps(ctx context.Context) []BlacklistEntry {
	fcm := cache.GetFallbackInstance()
	keys := fcm.GetKeysByPrefix(ctx, blacklistPrefix)
	var entries []BlacklistEntry
	for _, key := range keys {
		val, ok := fcm.Get(ctx, key)
		if !ok {
			continue
		}
		var entry BlacklistEntry
		if err := json.Unmarshal([]byte(val), &entry); err == nil {
			entries = append(entries, entry)
		}
	}
	return entries
}

func (s *sAppIpBlacklist) GetBlacklistDetail(ctx context.Context, ip string) (*BlacklistEntry, bool) {
	if ip == "" {
		return nil, false
	}
	fcm := cache.GetFallbackInstance()
	val, ok := fcm.Get(ctx, blacklistPrefix+ip)
	if !ok {
		return nil, false
	}
	var entry BlacklistEntry
	if err := json.Unmarshal([]byte(val), &entry); err != nil {
		return nil, false
	}
	return &entry, true
}

var _ = g.Log
