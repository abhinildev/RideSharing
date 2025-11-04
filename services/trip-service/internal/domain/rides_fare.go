package domain

import (
	pb "ride-sharing/shared/proto/trip"
	tripTypes "ride-sharing/services/trip-service/pkg/types"
	"go.mongodb.org/mongo-driver/bson/primitive"
	//"golang.org/x/net/route"
)

type RideFareModel struct{
	Id primitive.ObjectID
	UserId string
	PackageSlug string
	TotalPriceInCents float64
	Route  *tripTypes.OsrmApiResponse
}
func (r *RideFareModel) ToProto() *pb.RideFare{
 return &pb.RideFare{
	Id:r.Id.Hex(),
	UserID:r.UserId,
	PackageSlug:r.PackageSlug,
	TotalPriceInCents:r.TotalPriceInCents,
 }
}
func ToRideFaresProto(fares []*RideFareModel) []*pb.RideFare{
	var protoFares []*pb.RideFare
	for _,f:=range fares {
		protoFares=append(protoFares,f.ToProto())
	}
	return protoFares

}