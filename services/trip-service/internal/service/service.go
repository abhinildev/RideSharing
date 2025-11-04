package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"ride-sharing/services/trip-service/internal/domain"
	tripTypes "ride-sharing/services/trip-service/pkg/types"

	//"ride-sharing/shared/proto/trip"
	"ride-sharing/shared/proto/trip"
	"ride-sharing/shared/types"
	pb "ride-sharing/shared/proto/driver"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type service struct{
	repo domain.TripRepository
}

func NewService(repo domain.TripRepository) *service{
	return &service{
		repo: repo,
	}
}

func (s *service) CreateTrip(ctx context.Context,fare *domain.RideFareModel)(*domain.TripModel ,error){
	
	t := &domain.TripModel{
		ID: 		primitive.NewObjectID(),
		UserId: 	fare.UserId,
		Status: 	"pending",
		RideFare: 	fare,
		Driver: &trip.TripDriver{},
	}
	return s.repo.CreateTrip(ctx,t)

}

func (s *service)GetRoute(ctx context.Context, pickup,destination *types.Coordinate)(*tripTypes.OsrmApiResponse,error){
	
	baseURL :="http://router.project-osrm.org"
	url := fmt.Sprintf("%s/route/v1/driving/%f,%f;%f,%f?overview=full&geometries=geojson",
		baseURL,
		pickup.Longitude, pickup.Latitude, destination.Longitude, destination.Latitude)
	
	log.Printf("OSRM URL: %s", url)
	
	resp,err :=http.Get(url)
	if err !=nil{
		return nil,fmt.Errorf("failed to fetch route from OSRM API:%v",err)
	}
	defer resp.Body.Close()
	
	log.Printf("OSRM Response Status: %d", resp.StatusCode)
	
	body,err :=io.ReadAll(resp.Body)
	if err!=nil{
		return nil,fmt.Errorf("failed to read the response: %v",err)
	}
	
	log.Printf("OSRM Raw Response: %s", string(body))
	
	var routeResp tripTypes.OsrmApiResponse
	if err :=json.Unmarshal(body,&routeResp); err!=nil{
		return nil , fmt.Errorf("failed to parse response : %v",err)
	}
	
	log.Printf("Parsed Response: %+v", routeResp)
	log.Printf("Number of routes: %d", len(routeResp.Routes))
	
	return &routeResp,nil
}
func (s *service) EstimatePackagesPriceWithRoute(route *tripTypes.OsrmApiResponse) []*domain.RideFareModel{
	baseFares:=getBaseFare()
	estimatedFares :=make([]*domain.RideFareModel,len(baseFares))
	for i,f :=range baseFares{
		estimatedFares[i]= estimatedFaresRoute(f,route)
	}
	return estimatedFares
}
func (s *service) GenerateTripFares(ctx context.Context,rideFares []*domain.RideFareModel,userID string,route *tripTypes.OsrmApiResponse)([]*domain.RideFareModel,error){
	fares :=make([]*domain.RideFareModel,len(rideFares))
	for i,f :=range rideFares {
		id :=primitive.NewObjectID()
		//fare :=primitive.NewObjectID()
		fare:=&domain.RideFareModel{
			UserId:            userID,
			Id:                id,
			TotalPriceInCents: f.TotalPriceInCents,
			PackageSlug:       f.PackageSlug,
			Route:route,
		}
		if err :=s.repo.SaveRideFare(ctx,fare); err!=nil{
			return nil,fmt.Errorf("failed to save trip fare: %w",err)
		}
		fares[i]=fare
	}
	return fares,nil

}
func estimatedFaresRoute(f *domain.RideFareModel,route *tripTypes.OsrmApiResponse) *domain.RideFareModel{
	//distance
	//time
	//car price
	pricingCfg :=tripTypes.DefaultPricingConfig()
	carPackagePrice :=f.TotalPriceInCents

	distanceKm:=route.Routes[0].Distance
	durationInMinutes :=route.Routes[0].Duration
	distanceFare :=distanceKm * pricingCfg.PricingPerMinute
	timeFare:=durationInMinutes*pricingCfg.PricingPerMinute
	totalPrice :=carPackagePrice + distanceFare +timeFare
	return &domain.RideFareModel{
		TotalPriceInCents: totalPrice,
		PackageSlug:f.PackageSlug,
	}

}
func getBaseFare()[]*domain.RideFareModel{
	return []*domain.RideFareModel{
{		PackageSlug:"suv",
		TotalPriceInCents:200,	
},
{
	PackageSlug:"sedan",
	TotalPriceInCents:350,
},{
	PackageSlug:"van",
	TotalPriceInCents:400,
},
{
	PackageSlug:"luxury",
	TotalPriceInCents:1000,
},
	}
}
func (s *service) GetAndValidateFare(ctx context.Context,fareID,userID string)(*domain.RideFareModel,error){
	fare,err :=s.repo.GetRideFareByID(ctx,fareID)
	if err!=nil{
		return nil,fmt.Errorf("failed to get trip fare: %v",err)
	}

	if fare == nil {
		return nil, fmt.Errorf("fare does not exist")
	}

	
	if userID != fare.UserId {
		return nil, fmt.Errorf("fare does not belong to the user")
	}
	return fare,nil
}
func (s *service) GetTripByID(ctx context.Context, id string) (*domain.TripModel, error) {
	return s.repo.GetTripByID(ctx, id)
}

func (s *service) UpdateTrip(ctx context.Context, tripID string, status string, driver *pb.Driver) error {
	return s.repo.UpdateTrip(ctx, tripID, status, driver)
}