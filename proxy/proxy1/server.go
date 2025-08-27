package proxy1

type server interface {
	handleRequest(string, string) (int, string)
}
