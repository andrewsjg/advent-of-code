package Puzzle13

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

//type list []listItem

type list struct {
	children []list
	number   int
}

func RunSolution(inputFilePath string) {
	//parseInput(inputFilePath)

	myList := convertPacket("[[4,4],4,4]")

	fmt.Println(myList)

}

func parseInput(inputFilePath string) {
	packetData, err := os.Open(inputFilePath)
	if err != nil {
		fmt.Println(("There was an error reading input: ") + err.Error())
		return
	}
	defer packetData.Close()

	packetReader := bufio.NewReader(packetData)

	left := true

	leftPacket := ""
	rightPacket := ""

	for {
		packetLine, _, err := packetReader.ReadLine()
		if err == io.EOF {
			break
		}

		packet := string(packetLine)

		if left {
			leftPacket = packet
			//fmt.Printf("Left Packet: %s\n", packet)

			left = false
		} else if packet != "" {
			rightPacket = packet
			fmt.Printf("Left Packet: %s Right Packet: %s\n", leftPacket, rightPacket)
			// Do the Comparison here?
			//convertPacket(leftPacket)

		} else {
			left = true
		}
	}
}

func convertPacket(packet string) (itemList list) {
	//item := list{}
	//item.number = -1

	//strip off the opening and closing brackets
	if packet[0] == '[' && packet[len(packet)-1] == ']' {
		packet = packet[1 : len(packet)-1]
	}

	//fmt.Println(packet)

	//for _, chr := range packet {
	i := 0
	for i < len(packet) {

		chr := packet[i]

		if chr == '[' {
			// Item is a list
			sublist := packet[strings.Index(packet, "[") : strings.LastIndex(packet, "]")+1]

			childItem := convertPacket(sublist)
			itemList.children = append(itemList.children, childItem)

			i = strings.LastIndex(packet, "]") + 1

		} else {
			if chr != ',' {
				num, err := strconv.Atoi(string(chr))
				if err != nil {
					fmt.Println("Error converting chr to integer: " + err.Error())
					panic(1)
				}
				itemList.number = num
				//items = append((items), item)
			}
			i++
		}
	}

	return itemList
}

func makeList(item string) list {
	aList := list{}

	return aList
}
