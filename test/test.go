package main

import (
	"flag"
	"fmt"
	"log"
	"net"

	"github.com/aserto-dev/go-directory/aserto/directory/exporter/v3"
	"github.com/aserto-dev/go-directory/aserto/directory/importer/v3"
	"github.com/aserto-dev/go-directory/aserto/directory/reader/v3"
	"github.com/aserto-dev/go-directory/aserto/directory/writer/v3"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type server struct {
	reader.UnimplementedReaderServer
	writer.UnimplementedWriterServer
	importer.UnimplementedImporterServer
	exporter.UnimplementedExporterServer
}

var port int

func main() {
	flag.IntVar(&port, "port", 8282, "port number")
	flag.Parse()

	lis, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()

	reader.RegisterReaderServer(s, &server{})
	writer.RegisterWriterServer(s, &server{})
	exporter.RegisterExporterServer(s, &server{})
	importer.RegisterImporterServer(s, &server{})

	reflection.Register(s)

	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
