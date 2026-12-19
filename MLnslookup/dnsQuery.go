package main

import (
	"encoding/binary"
	"strings"
)

//Header
// 2 bytes each fields
// Transaction ID:     0x1234
// Flags:              0x0100
// Questions:          1
// Answer RRs:         0
// Authority RRs:      0
// Additional RRs:     0
//
// Length prefix lables of each query, length of each prefix length field is also 2 bytes, max length of each lable is 63 bytes(not chars)
// Bytes	Meaning
// 06	First label has 6 characters
// 67 6F 6F 67 6C 65	google
// 03	Second label has 3 characters
// 63 6F 6D	com
// 00	End of domain name

// After the domain name, two more fields follow(each 2 bytes):
// Field	Value	Meaning
// QTYPE	00 01	A record (IPv4)
// QCLASS	00 01	IN (Internet)

const FLAGS = 0x0100
const ANSWER_RRS = 0
const AUTHORITY_RRS = 0
const ADDITIONAL_RRS = 0

const QTYPE = 0x0001
const QCLASS = 0x0001

type DnsQuery struct {
}

func CreateDnsPacket(domainName string) []byte {
	var buffer []byte

	buffer = addDnsQueryHeader(1, 0x0001, buffer)
	buffer = createDnsQuestion(domainName, buffer)
	buffer = addLastFields(buffer)
	return buffer
}

func addLastFields(buffer []byte) []byte {
	buffer = appendUint16(buffer, uint16(QTYPE))
	buffer = appendUint16(buffer, uint16(QCLASS))
	return buffer
}

func createDnsQuestion(targetDomain string, buffer []byte) []byte {

	labelList := strings.Split(targetDomain, ".")

	for _, lable := range labelList {
		buffer = append(buffer, byte(len(lable)))
		buffer = append(buffer, []byte(lable)...)
	}
	buffer = append(buffer, byte(0))
	return buffer
}

func addDnsQueryHeader(questionsCount int, transactionId int, buffer []byte) []byte {

	buffer = appendUint16(buffer, uint16(transactionId))
	buffer = appendUint16(buffer, uint16(FLAGS))
	buffer = appendUint16(buffer, uint16(questionsCount))
	buffer = appendUint16(buffer, uint16(ANSWER_RRS))
	buffer = appendUint16(buffer, uint16(AUTHORITY_RRS))
	buffer = appendUint16(buffer, uint16(ADDITIONAL_RRS))

	return buffer
}

func appendUint16(buf []byte, v uint16) []byte {
	var temp [2]byte
	binary.BigEndian.PutUint16(temp[:], v)
	return append(buf, temp[:]...)
}
