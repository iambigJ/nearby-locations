package main

import (
	"context"
	"fmt"
	"log"

	pb "nearby-locations/pb"
)

func runCityExamples(ctx context.Context, stateCli pb.StateServiceClient, cityCli pb.CityServiceClient) {
	fmt.Println("\n========== CityService ==========")

	// Seed a state so we have a valid state_id to reference.
	tehran, err := stateCli.CreateState(ctx, &pb.CreateStateRequest{Name: "Tehran"})
	if err != nil {
		log.Printf("seed CreateState error: %v", err)
		return
	}
	stateID := tehran.GetId()
	fmt.Printf("(seeded state id=%s)\n", stateID)

	// ── CreateCity ───────────────────────────────────────────────────────────
	localName := "تهران"
	pointWKT := "POINT(51.388974 35.744322)"

	fmt.Println("\n[CreateCity] Tehran city")
	tehranCity, err := cityCli.CreateCity(ctx, &pb.CreateCityRequest{
		Name:      "Tehran",
		LocalName: &localName,
		StateId:   stateID,
		PointWkt:  &pointWKT,
	})
	if err != nil {
		log.Printf("CreateCity (Tehran) error: %v", err)
		return
	}
	printCity(tehranCity)

	karajLocal := "کرج"
	karajWKT := "POINT(50.938719 35.835667)"
	fmt.Println("\n[CreateCity] Karaj city")
	karajCity, err := cityCli.CreateCity(ctx, &pb.CreateCityRequest{
		Name:      "Karaj",
		LocalName: &karajLocal,
		StateId:   stateID,
		PointWkt:  &karajWKT,
	})
	if err != nil {
		log.Printf("CreateCity (Karaj) error: %v", err)
		return
	}
	printCity(karajCity)

	// ── ListCities ───────────────────────────────────────────────────────────
	fmt.Printf("\n[ListCities] state_id=%s limit=10 page=1\n", stateID)
	listResp, err := cityCli.ListCities(ctx, &pb.ListCitiesRequest{
		StateId: &stateID,
		Limit:   10,
		Page:    1,
	})
	if err != nil {
		log.Printf("ListCities error: %v", err)
		return
	}
	for _, ct := range listResp.GetCities() {
		printCity(ct)
	}

	// ── GetCity ──────────────────────────────────────────────────────────────
	fmt.Printf("\n[GetCity] id=%s\n", tehranCity.GetId())
	got, err := cityCli.GetCity(ctx, &pb.GetCityRequest{Id: tehranCity.GetId()})
	if err != nil {
		log.Printf("GetCity error: %v", err)
		return
	}
	printCity(got)

	// ── UpdateCity ───────────────────────────────────────────────────────────
	newName := "Tehran Metro"
	fmt.Printf("\n[UpdateCity] id=%s name=%q\n", tehranCity.GetId(), newName)
	updated, err := cityCli.UpdateCity(ctx, &pb.UpdateCityRequest{
		Id:   tehranCity.GetId(),
		Name: &newName,
	})
	if err != nil {
		log.Printf("UpdateCity error: %v", err)
		return
	}
	printCity(updated)

	// ── GetClosestCities ─────────────────────────────────────────────────────
	// Coordinates roughly at central Tehran.
	lat, long := 35.6892, 51.3890
	fmt.Printf("\n[GetClosestCities] lat=%.4f long=%.4f\n", lat, long)
	closest, err := cityCli.GetClosestCities(ctx, &pb.GetClosestCitiesRequest{
		Lat:  lat,
		Long: long,
	})
	if err != nil {
		log.Printf("GetClosestCities error: %v", err)
		return
	}
	fmt.Printf("  radius_km=%.2f  results=%d\n", closest.GetRadiusKm(), len(closest.GetItems()))
	for _, item := range closest.GetItems() {
		printClosestCity(item)
	}

	// ── DeleteCity ───────────────────────────────────────────────────────────
	fmt.Printf("\n[DeleteCity] id=%s\n", karajCity.GetId())
	_, err = cityCli.DeleteCity(ctx, &pb.DeleteCityRequest{Id: karajCity.GetId()})
	if err != nil {
		log.Printf("DeleteCity error: %v", err)
		return
	}
	fmt.Println("Deleted successfully")
}

func printCity(c *pb.City) {
	localName := "(none)"
	if c.LocalName != nil {
		localName = *c.LocalName
	}
	pointWKT := "(none)"
	if c.PointWkt != "" {
		pointWKT = c.PointWkt
	}
	fmt.Printf("  City { id=%s name=%q local_name=%q state_id=%s point_wkt=%q }\n",
		c.GetId(), c.GetName(), localName, c.GetStateId(), pointWKT)
}

func printClosestCity(c *pb.ClosestCity) {
	localName := "(none)"
	if c.LocalName != nil {
		localName = *c.LocalName
	}
	fmt.Printf("  ClosestCity { id=%s name=%q local_name=%q state=%q distance_km=%.3f is_inside=%v }\n",
		c.GetId(), c.GetName(), localName, c.GetState().GetName(), c.GetDistanceKm(), c.GetIsInside())
}
