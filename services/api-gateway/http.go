package main

import (
	//"bytes"
	"encoding/json"
	"log"
	"ride-sharing/services/api-gateway/grpc_client"
	"ride-sharing/shared/contracts"
	"time"
	//"ride-sharing/services/api-gateway"

	//"log"
	"net/http"
)

func handleTripPreview(w http.ResponseWriter,r *http.Request){
	time.Sleep(time.Second * 9)
	var reqBody previewTripRequest
	if err:=json.NewDecoder(r.Body).Decode(&reqBody);err !=nil{
		http.Error(w,"failed to parse JSON data",http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	
	if reqBody.UserID ==""{
		http.Error(w,"UserID required",http.StatusBadRequest)
		return
	}
	//jsonBody,_ :=json.Marshal(reqBody)
	//reader:=bytes.NewReader(jsonBody)
	tripService,err :=grpc_client.NewTripServiceClient()
	if err!=nil{
		log.Fatal(err)
	}
	defer tripService.Close()
	
	tripPreview,err :=tripService.Client.PreviewTrip(r.Context(),reqBody.toProto())
	if err!=nil{
		log.Printf("Failed to preview a trip: %v",err)
		http.Error(w,"Failed to preview trip",http.StatusInternalServerError)
		return
	}
	// resp,err :=http.Post("http://trip-service:8083/preview","application/json",reader)
	// if err!=nil{
	// 	log.Println(err) 
	// 	return
	// }
	// defer resp.Body.Close()
	// var respBody any

	// if err:=json.NewDecoder(resp.Body).Decode(&respBody);err !=nil{
	// 	http.Error(w,"failed to parse JSON data from trip service",http.StatusBadRequest)
	// 	log.Println(err)
	// 	return
	// }
	response :=contracts.APIResponse{Data:tripPreview}

	writeJSON(w,http.StatusCreated,response)
}
func handleTripStart(w http.ResponseWriter,r *http.Request){
	var reqBody startTripRequest
	if err:=json.NewDecoder(r.Body).Decode(&reqBody);err !=nil{
		http.Error(w,"failed to parse JSON data",http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	tripService,err :=grpc_client.NewTripServiceClient()
	if err!=nil{
		log.Fatal(err)
	}
	defer tripService.Close()
	trip,err:=tripService.Client.CreateTrip(r.Context(),reqBody.toCreateTripProto())
	if err!=nil{
		log.Printf("Failed to start a trip: %v",err)
		http.Error(w,"Failed to start trip",http.StatusInternalServerError)
		return
	}
	response :=contracts.APIResponse{Data:trip}

	writeJSON(w,http.StatusCreated,response)
}