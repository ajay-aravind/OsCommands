package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"strings"
)

const (
	TypeA    uint16 = 1
	TypeAAAA uint16 = 28
	ClassIN  uint16 = 1
)

type DNSHeader struct {
	ID      uint16
	Flags   uint16
	QDCount uint16
	ANCount uint16
	NSCount uint16
	ARCount uint16
}

type DNSRecord struct {
	Name  string
	Type  uint16
	Class uint16
	TTL   uint32
	IP    net.IP
}

type DNSResponse struct {
	Header  DNSHeader
	Answers []DNSRecord
}

func decodeName(msg []byte, offset *int) (string, error) {
	var labels []string

	pos := *offset
	nextOffset := -1
	visited := make(map[int]bool)
	totalLen := 0

	for {
		if pos >= len(msg) {
			return "", fmt.Errorf("unexpected end of DNS name")
		}

		length := msg[pos]

		// Compression pointer: 11xxxxxx xxxxxxxx
		if length&0xC0 == 0xC0 {
			if pos+1 >= len(msg) {
				return "", fmt.Errorf("incomplete compression pointer")
			}

			pointer := int(binary.BigEndian.Uint16(msg[pos:pos+2]) & 0x3FFF)

			// DNS compression pointers refer to earlier offsets.
			if pointer >= pos {
				return "", fmt.Errorf("invalid compression pointer: %d", pointer)
			}

			if visited[pointer] {
				return "", fmt.Errorf("compression pointer loop")
			}

			visited[pointer] = true

			if nextOffset == -1 {
				nextOffset = pos + 2
			}

			pos = pointer
			continue
		}

		// 01xxxxxx and 10xxxxxx are reserved.
		if length&0xC0 != 0 {
			return "", fmt.Errorf("reserved DNS label encoding")
		}

		pos++

		// Zero-length label marks the end of the name.
		if length == 0 {
			if nextOffset == -1 {
				nextOffset = pos
			}
			break
		}

		labelLen := int(length)

		if pos+labelLen > len(msg) {
			return "", fmt.Errorf("truncated DNS label")
		}

		totalLen += labelLen + 1
		if totalLen > 255 {
			return "", fmt.Errorf("DNS name exceeds 255 bytes")
		}

		labels = append(labels, string(msg[pos:pos+labelLen]))
		pos += labelLen
	}

	*offset = nextOffset

	return strings.Join(labels, "."), nil
}

func parseHeader(msg []byte) (DNSHeader, error) {
	if len(msg) < 12 {
		return DNSHeader{}, fmt.Errorf("DNS packet too short")
	}

	h := DNSHeader{
		ID:      binary.BigEndian.Uint16(msg[0:2]),
		Flags:   binary.BigEndian.Uint16(msg[2:4]),
		QDCount: binary.BigEndian.Uint16(msg[4:6]),
		ANCount: binary.BigEndian.Uint16(msg[6:8]),
		NSCount: binary.BigEndian.Uint16(msg[8:10]),
		ARCount: binary.BigEndian.Uint16(msg[10:12]),
	}

	// QR bit: 1 means response.
	if h.Flags&0x8000 == 0 {
		return DNSHeader{}, fmt.Errorf("packet is not a DNS response")
	}

	return h, nil
}

func skipQuestions(msg []byte, offset *int, count uint16) error {
	for i := 0; i < int(count); i++ {
		_, err := decodeName(msg, offset)
		if err != nil {
			return err
		}

		// QTYPE (2 bytes) + QCLASS (2 bytes)
		if *offset+4 > len(msg) {
			return fmt.Errorf("truncated DNS question")
		}

		*offset += 4
	}

	return nil
}

func parseRecords(
	msg []byte,
	offset *int,
	count uint16,
	collect bool,
) ([]DNSRecord, error) {

	var records []DNSRecord

	for i := 0; i < int(count); i++ {

		name, err := decodeName(msg, offset)
		if err != nil {
			return nil, err
		}

		// TYPE (2) + CLASS (2) + TTL (4) + RDLENGTH (2)
		if *offset+10 > len(msg) {
			return nil, fmt.Errorf("truncated resource record header")
		}

		rrType := binary.BigEndian.Uint16(msg[*offset : *offset+2])
		rrClass := binary.BigEndian.Uint16(msg[*offset+2 : *offset+4])
		ttl := binary.BigEndian.Uint32(msg[*offset+4 : *offset+8])
		rdLength := int(binary.BigEndian.Uint16(msg[*offset+8 : *offset+10]))

		*offset += 10

		if rdLength > len(msg)-*offset {
			return nil, fmt.Errorf("truncated RDATA")
		}

		rdata := msg[*offset : *offset+rdLength]

		if collect && rrClass == ClassIN {
			var ip net.IP

			switch rrType {
			case TypeA:
				if rdLength != 4 {
					return nil, fmt.Errorf("invalid A record length: %d", rdLength)
				}
				ip = net.IP(rdata).To4()

			case TypeAAAA:
				if rdLength != 16 {
					return nil, fmt.Errorf("invalid AAAA record length: %d", rdLength)
				}
				ip = net.IP(rdata).To16()
			}

			if ip != nil {
				records = append(records, DNSRecord{
					Name:  name,
					Type:  rrType,
					Class: rrClass,
					TTL:   ttl,
					IP:    ip,
				})
			}
		}

		// Move to the next resource record.
		*offset += rdLength
	}

	return records, nil
}

func ParseResponse(msg []byte) (*DNSResponse, error) {

	header, err := parseHeader(msg)
	if err != nil {
		return nil, err
	}

	response := &DNSResponse{
		Header: header,
	}

	offset := 12

	// Question section
	err = skipQuestions(msg, &offset, header.QDCount)
	if err != nil {
		return nil, err
	}

	// Answer section
	answers, err := parseRecords(
		msg, &offset, header.ANCount, true,
	)
	if err != nil {
		return nil, err
	}

	response.Answers = answers

	// Authority section
	_, err = parseRecords(
		msg, &offset, header.NSCount, false,
	)
	if err != nil {
		return nil, err
	}

	// Additional section
	_, err = parseRecords(
		msg, &offset, header.ARCount, false,
	)
	if err != nil {
		return nil, err
	}

	return response, nil
}
