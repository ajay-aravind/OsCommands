package main

import (
	"fmt"
	"net"
	"os"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

func main() {

	const LOOP_COUNT = 10

	fmt.Println("starting ping")
	publicIP, err := getPublicIp(os.Args[1])

	if err != nil {
		fmt.Println("error while looking up address, error: " + err.Error())
		return
	}

	if publicIP == nil {
		fmt.Println("Unable to lookup host")
		return
	}

	fmt.Printf("Resolved %s to  %s\n", os.Args[1], publicIP)

	var publicIpAddr net.Addr = &net.IPAddr{
		IP: publicIP,
	}

	connection, error := icmp.ListenPacket("ip4:icmp", "0.0.0.0")
	panicIfError(error)

	defer connection.Close()

	testId := 1305

	for i := 0; i < LOOP_COUNT; i++ {

		seq := i + 1

		msg := icmp.Message{
			Type: ipv4.ICMPTypeEcho,
			Code: 0,
			Body: &icmp.Echo{
				ID:   testId,
				Seq:  seq,
				Data: []byte("Ping! Send me a pong"),
			},
		}

		packetBytes, err := msg.Marshal(nil)
		panicIfError(err)
		error = sendIcmpPacket(connection, packetBytes, publicIpAddr, msg)
		if error != nil {
			fmt.Println("Error in ping attempt: " + error.Error())
		}
	}

}

func sendIcmpPacket(connection *icmp.PacketConn, packetBytes []byte, publicIpAddr net.Addr, message icmp.Message) error {
	start := time.Now()

	_, err := connection.WriteTo(packetBytes, publicIpAddr)
	panicIfError(err)

	err = connection.SetReadDeadline(time.Now().Add(2 * time.Second))
	panicIfError(err)

	readBuffer := make([]byte, 1500)

	n, peer, err := connection.ReadFrom(readBuffer)

	panicIfError(err)

	// Parse received ICMP packet.
	received, err := icmp.ParseMessage(1, readBuffer[:n])
	panicIfError(err)

	if received.Type == ipv4.ICMPTypeEchoReply {
		echoBody, ok := received.Body.(*icmp.Echo)
		if !ok {
			return fmt.Errorf("unexpected ping reply")
		}

		expectedSeqNo := message.Body.(*icmp.Echo).Seq

		if echoBody.Seq == expectedSeqNo {
			fmt.Printf("Reply from %v: time=%v\n", peer, time.Since(start))
		}

	} else {
		fmt.Printf("Received ICMP message: %v\n", received.Type)
	}

	return nil
}

func panicIfError(err error) {
	if err != nil {
		panic(err)
	}
}

func getPublicIp(domainName string) (net.IP, error) {
	records, err := net.LookupIP(domainName)
	if err != nil {
		return nil, err
	}

	// for _, ip := range records {
	// 	fmt.Println(ip.To4())
	// }

	if len(records) > 0 {
		return records[0].To4(), nil
	} else {
		return nil, nil
	}
}
