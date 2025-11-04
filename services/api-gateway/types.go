package main

//import "go/types"
import ("ride-sharing/shared/types"
  pb "ride-sharing/shared/proto/trip"
)

type previewTripRequest struct {
	UserID string 				`json:"userID"`
	Pickup types.Coordinate		`json:"pickup"`	
	Destination types.Coordinate `json:"destination"`
}
type startTripRequest struct {
	RiderFareID string `json:"rideFareID"`
	UserID		string `json:"userID"`
}
func (c *startTripRequest) toCreateTripProto() *pb.CreateTripRequest {
return &pb.CreateTripRequest{
	RideFareID:c.RiderFareID,
	UserID: c.UserID,
}
}
func (p *previewTripRequest) toProto() *pb.PreviewTripRequest{
	return &pb.PreviewTripRequest{
		UserID:p.UserID,
		StartLocation:&pb.Coordinate{
			Latitude: p.Pickup.Latitude,
			Longitude: p.Pickup.Longitude,
		},
		EndLocation: &pb.Coordinate{
			Latitude: p.Destination.Latitude,
			Longitude: p.Destination.Longitude,
		},
	}
}