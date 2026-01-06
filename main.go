package main


import (
 "fmt"
 "net"
 "bufio" 
 "strings"
 )


func main(){
	fmt.Println("Hello Starting the tcp listener at port 8089")
	listener,err := net.Listen("tcp",":8089")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	fmt.Println("Server running on http://localhost:8089 ")
	for{

		conn,err := listener.Accept()
		if err != nil {
			fmt.Println("Error creating connection")
			continue
		}
		go handleConnection(conn)


		
	}



}

func handleConnection(conn net.Conn){
	defer conn.Close()

	reader := bufio.NewReader(conn)

	requestLine,err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading",err)
	}
	fmt.Println("Request",requestLine)

	requestLine = strings.TrimSpace(requestLine)
	
	parts := strings.Fields(requestLine)

	if(len(parts) < 2){
		writeResponse(conn,400,"Malformed Request Line","")
		return
	}

	method := parts[0]
	path := parts[1]




	switch method{
		case "GET":
			handleGET(conn,path)
		case "POST":
			handlePOST(conn,path,reader)
		case "DELETE":
			handleDELETE(conn,path)
		default:
		    writeResponse(conn, 405, "Method Not Allowed", "Method "+method+" not allowed")
	}
		




}

func writeResponse(conn net.Conn, statusCode int, statusText, body string){
	response := fmt.Sprintf(
		"HTTP/1.1 %d %s\r\nContent-Length: %d\r\nContent-Type: text/plain\r\n\r\n%s",
		statusCode,
		statusText,
		len(body),
		body,
	)
	conn.Write([]byte (response))
}

func handleGET(conn net.Conn, path string) {
	body := fmt.Sprintf("You sent a GET request to %s", path)
	writeResponse(conn, 200, "OK", body)
}

func handlePOST(conn net.Conn, path string, reader *bufio.Reader) {
	bodyBytes, _ := reader.ReadString('\n')
	body := fmt.Sprintf("You sent a POST request to %s with body: %s", path, strings.TrimSpace(bodyBytes))
	writeResponse(conn, 200, "OK", body)
}

func handleDELETE(conn net.Conn, path string) {
	body := fmt.Sprintf("You sent a DELETE request to %s", path)
	writeResponse(conn, 200, "OK", body)
}
