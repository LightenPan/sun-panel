package docker

type ApiDockerGroup struct {
	Container Container
	Market    Market
	Image     Image
	Network   Network
	Volume    Volume
	System    System
	Compose   Compose
	Events    Events
}
