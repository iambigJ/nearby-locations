package main

import (
	"context"
	"fmt"
	"log"

	pb "nearby-locations/pb"
)

func runStateExamples(ctx context.Context, c pb.StateServiceClient) {
	fmt.Println("\n========== StateService ==========")

	// // ── CreateState ──────────────────────────────────────────────────────────
	fmt.Println("\n[CreateState] Tehran")
	tehran, err := c.CreateState(ctx, &pb.CreateStateRequest{Name: "Tehran"})
	if err != nil {
		log.Printf("CreateState (Tehran) error: %v", err)
		return
	}
	printState(tehran)


	// ── ListStates ───────────────────────────────────────────────────────────
	fmt.Println("\n[ListStates]")
	listResp, err := c.ListStates(ctx, &pb.ListStatesRequest{})
	if err != nil {
		log.Printf("ListStates error: %v", err)
		return
	}
	for _, s := range listResp.GetStates() {
		printState(s)
	}

	// // ── GetState ─────────────────────────────────────────────────────────────
	// fmt.Printf("\n[GetState] id=%s\n", tehran.GetId())
	// got, err := c.GetState(ctx, &pb.GetStateRequest{Id: tehran.GetId()})
	// if err != nil {
	// 	log.Printf("GetState error: %v", err)
	// 	return
	// }
	// printState(got)

	// // ── UpdateState ──────────────────────────────────────────────────────────
	// updatedName := "Isfahan Province"
	// fmt.Printf("\n[UpdateState] id=%s name=%q\n", isfahan.GetId(), updatedName)
	// updated, err := c.UpdateState(ctx, &pb.UpdateStateRequest{
	// 	Id:   isfahan.GetId(),
	// 	Name: &updatedName,
	// })
	// if err != nil {
	// 	log.Printf("UpdateState error: %v", err)
	// 	return
	// }
	// printState(updated)

	// // ── DeleteState ──────────────────────────────────────────────────────────
	// fmt.Printf("\n[DeleteState] id=%s\n", isfahan.GetId())
	// _, err = c.DeleteState(ctx, &pb.DeleteStateRequest{Id: isfahan.GetId()})
	// if err != nil {
	// 	log.Printf("DeleteState error: %v", err)
	// 	return
	// }
	// fmt.Println("Deleted successfully")
}

func printState(s *pb.State) {
	fmt.Printf("  State { id=%s name=%q created_at=%s }\n",
		s.GetId(), s.GetName(), s.GetCreatedAt().AsTime().Format("2006-01-02 15:04:05"))
}
