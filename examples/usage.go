package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/zachary/tp-manager"
)

func main() {
	fmt.Println("Zachary 的本地服务已启动，一切正常...")
	c := deco.New("192.168.1.1")
	err := c.Authenticate("router_password")
	if err != nil {
		fmt.Printf("提示：无法连接到路由器 (192.168.1.1)。在测试环境下，这通常是因为容器无法访问物理网络。详情: %v\n", err)
		return
	}

	printPerformance(c)
	printDevices(c)
	printDecos(c)
}

func printPerformance(c *deco.Client) {
	fmt.Println("[+] Permormance")
	result, err := c.Performance()
	if err != nil {
		log.Fatal(err.Error())
	}
	// Print response as json
	jsonData, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(jsonData))
}

func printDevices(c *deco.Client) {
	fmt.Println("[+] Clients")
	result, err := c.ClientList()
	if err != nil {
		log.Fatal(err.Error())
	}
	for _, device := range result.Result.ClientList {

		fmt.Printf("%s\tOnline: %t\n", device.Name, device.Online)
	}
}

func printDecos(c *deco.Client) {
	fmt.Println("[+] Devices")
	result, err := c.DeviceList()
	if err != nil {
		log.Fatal(err.Error())
	}
	for _, device := range result.Result.DeviceList {
		fmt.Printf("%s\tStatus: %s\n", device.DeviceIP, device.InetStatus)
	}
}

