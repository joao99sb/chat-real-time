package network

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"io"
	"net"
)

const (
	OPNOP   = iota // 0 - Sem operação
	OPCLEAN        // 1 - Limpar tela
// OPMESSAGE             // 2 - Receber mensagem
// OPUSERJOINED          // 3 - Usuário entrou
// OPUSERLEFT            // 4 - Usuário saiu
// OPLISTUSERS           // 5 - Listar usuários
// OPCLEARHISTORY        // 6 - Limpar histórico
)

var OpNames = map[int]string{
	OPNOP:   "NOP",
	OPCLEAN: "CLEAN",
	// OPMESSAGE:      "MESSAGE",
	// OPUSERJOINED:   "USER_JOINED",
	// OPUSERLEFT:     "USER_LEFT",
	// OPLISTUSERS:    "LIST_USERS",
	// OPCLEARHISTORY: "CLEAR_HISTORY",
}

type RPC struct {
	Message string
	OP      string
}

func (m RPC) ToBytes() ([]byte, error) {
	var buf bytes.Buffer
	encoder := gob.NewEncoder(&buf)
	err := encoder.Encode(m)
	return buf.Bytes(), err
}

func FromBytes(data []byte) (*RPC, error) {
	buf := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buf)
	var rpc RPC
	err := decoder.Decode(&rpc)
	if err != nil {
		return nil, err
	}
	return &rpc, nil
}

// WriteFramedRPC writes an RPC with a 4-byte big-endian length prefix.
func WriteFramedRPC(conn net.Conn, rpc *RPC) error {
	if conn == nil {
		return fmt.Errorf("nil conn")
	}
	payload, err := rpc.ToBytes()
	if err != nil {
		return fmt.Errorf("encode rpc: %w", err)
	}
	var lengthBuf [4]byte
	binary.BigEndian.PutUint32(lengthBuf[:], uint32(len(payload)))
	// Write length then payload
	if _, err = conn.Write(lengthBuf[:]); err != nil {
		return fmt.Errorf("write length: %w", err)
	}
	if _, err = conn.Write(payload); err != nil {
		return fmt.Errorf("write payload: %w", err)
	}
	return nil
}

// ReadFramedRPC reads a length-prefixed RPC from an io.Reader.
func ReadFramedRPC(r io.Reader) (*RPC, error) {
	var lengthBuf [4]byte
	if _, err := io.ReadFull(r, lengthBuf[:]); err != nil {
		return nil, fmt.Errorf("read length: %w", err)
	}
	size := binary.BigEndian.Uint32(lengthBuf[:])
	if size == 0 {
		return nil, fmt.Errorf("empty frame")
	}
	payload := make([]byte, size)
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, fmt.Errorf("read payload: %w", err)
	}
	return FromBytes(payload)
}
