package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"time"
)

const (
	PROTOCOL            = "udp"
	DNS_SERVER          = "8.8.8.8:53"
	RETRY_COUNT         = 3
	REQUEST_TIMEOUT_SEC = 3
)

func main() {
	fmt.Println("Start nslookup")

	buffer := CreateDnsPacket(os.Args[1])
	printUint16(buffer)

	conn, err := net.Dial(PROTOCOL, DNS_SERVER)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	for i := 0; i < RETRY_COUNT; i++ {

		_, err = conn.Write(buffer)
		if err != nil {
			fmt.Println(err.Error())
			// Lets retry if there is an issue with wrting to the socket
			continue
		}

		conn.SetReadDeadline(time.Now().Add(2 * time.Second))

		var readBuffer []byte = make([]byte, 2000)
		_, err = conn.Read(readBuffer)

		if err != nil {
			fmt.Println(err.Error())
			// Lets retry if there is an issue with reading from the socket
			continue
		}

		dnsResponse, err := ParseResponse(readBuffer)

		if err != nil {
			fmt.Println(err.Error())
			// Lets retry if there is an issue with parsing the dns response
			continue
		}

		fmt.Printf("Transaction ID: %04X\n", dnsResponse.Header.ID)
		fmt.Printf("Response code: %d\n", dnsResponse.Header.Flags&0x000F)
		fmt.Printf("Answer count: %d\n", dnsResponse.Header.ANCount)

		for _, record := range dnsResponse.Answers {
			fmt.Printf(
				"Name: %-25s Type: %-2d IP: %-20s TTL: %d\n",
				record.Name,
				record.Type,
				record.IP.String(),
				record.TTL,
			)
		}

		// if we reach here, let's break simply since the operation is successful
		break
	}
}

func printUint16(buf []byte) {
	for i := 0; i+1 < len(buf); i += 2 {
		value := binary.BigEndian.Uint16(buf[i : i+2])
		fmt.Printf("%04X ", value)
	}
	fmt.Println()
}

func panicIfError(err error) {
	if err != nil {
		panic(err)
	}
}

func printErrorAndContinue(err error) {
	fmt.Println(err.Error())
}
