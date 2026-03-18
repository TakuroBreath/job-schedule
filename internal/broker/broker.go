package broker

import (
	"github.com/TakuroBreath/job-schedule/api"
	"google.golang.org/grpc"
)

type Broker struct {
	api.UnimplementedBrokerServer
}

func NewBroker() *Broker {
	return &Broker{}
}

func (b *Broker) Tasks(stream grpc.BidiStreamingServer[api.Payload, api.Answer]) error {
	ctx := stream.Context()

	stream.Send(&api.Answer{})
	stream.Recv()
}
