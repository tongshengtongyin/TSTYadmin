package volcrtc

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math/rand"
	"time"
)

const (
	version       = "001"
	privPublishStream    = 0
	privSubscribeStream  = 4
)

type AccessToken struct {
	appID    string
	appKey   string
	roomID   string
	userID   string
	nonce    int32
	issuedAt int32
	expireAt int32
}

func GenerateToken(appID, appKey, roomID, userID string, expireSeconds int64) (string, error) {
	now := time.Now().Unix()
	token := &AccessToken{
		appID:    appID,
		appKey:   appKey,
		roomID:   roomID,
		userID:   userID,
		nonce:    rand.Int31(),
		issuedAt: int32(now),
		expireAt: int32(now + expireSeconds),
	}
	return token.build()
}

func (t *AccessToken) build() (string, error) {
	msg, err := t.packMsg()
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, []byte(t.appKey))
	mac.Write(msg)
	signature := mac.Sum(nil)

	combined := append(msg, signature...)
	encoded := base64.StdEncoding.EncodeToString(combined)
	return version + t.appID + encoded, nil
}

func (t *AccessToken) packMsg() ([]byte, error) {
	buf := make([]byte, 0, 256)

	nonceBuf := make([]byte, 4)
	binary.LittleEndian.PutUint32(nonceBuf, uint32(t.nonce))
	buf = append(buf, nonceBuf...)

	issuedBuf := make([]byte, 4)
	binary.LittleEndian.PutUint32(issuedBuf, uint32(t.issuedAt))
	buf = append(buf, issuedBuf...)

	expireBuf := make([]byte, 4)
	binary.LittleEndian.PutUint32(expireBuf, uint32(t.expireAt))
	buf = append(buf, expireBuf...)

	roomIDBytes := []byte(t.roomID)
	roomLenBuf := make([]byte, 2)
	binary.LittleEndian.PutUint16(roomLenBuf, uint16(len(roomIDBytes)))
	buf = append(buf, roomLenBuf...)
	buf = append(buf, roomIDBytes...)

	userIDBytes := []byte(t.userID)
	userLenBuf := make([]byte, 2)
	binary.LittleEndian.PutUint16(userLenBuf, uint16(len(userIDBytes)))
	buf = append(buf, userLenBuf...)
	buf = append(buf, userIDBytes...)

	privileges := []uint16{privPublishStream, privSubscribeStream}
	privCountBuf := make([]byte, 2)
	binary.LittleEndian.PutUint16(privCountBuf, uint16(len(privileges)))
	buf = append(buf, privCountBuf...)

	for _, priv := range privileges {
		privKeyBuf := make([]byte, 2)
		binary.LittleEndian.PutUint16(privKeyBuf, priv)
		buf = append(buf, privKeyBuf...)

		privValBuf := make([]byte, 4)
		binary.LittleEndian.PutUint32(privValBuf, uint32(t.expireAt))
		buf = append(buf, privValBuf...)
	}

	return buf, nil
}

func GetAppID(ctx interface{ Value(any) any }) string {
	return ""
}

func GetRoomID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
