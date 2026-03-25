package main

import (
	"context"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"sync"
	"time"

	"github.com/avito-internships/test-backend-1-ocenb/internal/api"
	"github.com/google/uuid"
	vegeta "github.com/tsenart/vegeta/v12/lib"
)

var baseURL = flag.String("api-url", "http://localhost:8080", "URL for the test API")

type Config struct {
	Duration time.Duration
	Rate     uint64
	Command  string
}

type authSource struct {
	token string
}

func (s *authSource) BearerAuth(ctx context.Context, operationName api.OperationName) (api.BearerAuth, error) {
	return api.BearerAuth{Token: s.token}, nil
}

func main() {
	cmd := flag.String("cmd", "test", "Command: setup, test")
	duration := flag.Duration("duration", 10*time.Second, "Test duration")
	rate := flag.Uint64("rate", 100, "Requests per second (RPS)")
	flag.Parse()

	config := Config{
		Duration: *duration,
		Rate:     *rate,
		Command:  *cmd,
	}

	anonSrc := &authSource{token: ""}
	anonClient, err := api.NewClient(*baseURL, anonSrc)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to create anonymous client: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	loginRes, err := anonClient.DummyLoginPost(ctx, &api.DummyLoginPostReq{
		Role: api.DummyLoginPostReqRoleUser,
	})
	cancel()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to login: %v\n", err)
		os.Exit(1)
	}
	tokenRes, ok := loginRes.(*api.Token)
	if !ok {
		fmt.Fprintf(os.Stderr, "Error: unexpected login response type %T\n", loginRes)
		os.Exit(1)
	}

	authSrc := &authSource{token: tokenRes.Token}
	client, err := api.NewClient(*baseURL, authSrc)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to create authenticated client: %v\n", err)
		os.Exit(1)
	}

	switch config.Command {
	case "setup":
		setupTestData()
	case "test":
		if !runLoadTest(config, client) {
			os.Exit(1)
		}
	default:
		fmt.Println("Unknown command. Use: setup, test")
		os.Exit(1)
	}
}

func setupTestData() {
	fmt.Println("Setting up consistent test data for loadtest...")
	ctx := context.Background()

	adminClient, err := api.NewClient(*baseURL, &authSource{token: ""})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating admin client: %v\n", err)
		os.Exit(1)
	}
	loginRes, err := adminClient.DummyLoginPost(ctx, &api.DummyLoginPostReq{
		Role: api.DummyLoginPostReqRoleAdmin,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to login as admin: %v\n", err)
		os.Exit(1)
	}
	adminToken, ok := loginRes.(*api.Token)
	if !ok {
		fmt.Fprintf(os.Stderr, "Error: unexpected login payload\n")
		os.Exit(1)
	}

	authSrc := &authSource{token: adminToken.Token}
	authAdminClient, err := api.NewClient(*baseURL, authSrc)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating auth admin client: %v\n", err)
		os.Exit(1)
	}

	rooms := []struct {
		name     string
		capacity int
	}{
		{"Load Test Room 1", 10},
		{"Load Test Room 2", 20},
		{"Load Test Room 3", 5},
	}

	for _, rt := range rooms {
		fmt.Printf("Creating room %s...\n", rt.name)
		res, err := authAdminClient.RoomsCreatePost(ctx, &api.RoomsCreatePostReq{
			Name: rt.name,
		})
		if err != nil {
			fmt.Printf("Error creating room %s: %v\n", rt.name, err)
			continue
		}

		if created, ok := res.(*api.RoomsCreatePostCreated); ok {
			roomValue := created.GetRoom().Value
			fmt.Printf("Creating schedule for room %s...\n", rt.name)
			schedRes, err := authAdminClient.RoomsRoomIdScheduleCreatePost(ctx, &api.Schedule{
				RoomId:     roomValue.ID,
				DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7},
				StartTime:  "08:00",
				EndTime:    "20:00",
			}, api.RoomsRoomIdScheduleCreatePostParams{RoomId: roomValue.ID})
			if err != nil {
				fmt.Printf("Error creating schedule for room %s: %v\n", rt.name, err)
			} else if _, ok := schedRes.(*api.RoomsRoomIdScheduleCreatePostCreated); !ok {
				fmt.Printf("Unexpected schedule create response for room %s: %v\n", rt.name, schedRes)
			}
		} else {
			fmt.Printf("Unexpected room create response %T\n", res)
		}
	}

	fmt.Println("Test data setup completed.")
}

func runLoadTest(config Config, client *api.Client) bool {
	fmt.Printf("Running SLI validation test: duration=%v, rate=%d req/s\n", config.Duration, config.Rate)

	ctx := context.Background()
	roomsRes, err := client.RoomsListGet(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to get rooms for load testing: %v\n", err)
		return false
	}
	roomsOK, ok := roomsRes.(*api.RoomsListGetOK)
	if !ok || len(roomsOK.Rooms) == 0 {
		fmt.Println("No rooms found in database. Run 'make seed' or 'setup' first.")
		return false
	}

	validRoomIDs := make([]uuid.UUID, 0, len(roomsOK.Rooms))
	for _, r := range roomsOK.Rooms {
		validRoomIDs = append(validRoomIDs, r.ID)
	}
	fmt.Printf("Found %d rooms for slots rotation load test.\n", len(validRoomIDs))

	var metrics vegeta.Metrics
	var wg sync.WaitGroup

	resCh := make(chan *vegeta.Result, config.Rate*2)
	doneCh := make(chan struct{})

	go func() {
		for res := range resCh {
			metrics.Add(res)
		}
		close(doneCh)
	}()

	ticker := time.NewTicker(time.Second / time.Duration(config.Rate))
	defer ticker.Stop()

	timeout := time.After(config.Duration)

loop:
	for {
		select {
		case <-timeout:
			break loop
		case <-ticker.C:
			wg.Add(1)
			go func() {
				defer wg.Done()
				start := time.Now()

				code, err := executeOperation(ctx, client, validRoomIDs)
				latency := time.Since(start)

				res := &vegeta.Result{
					Code:      uint16(code),
					Timestamp: start,
					Latency:   latency,
				}

				if err != nil {
					res.Error = err.Error()
				}

				resCh <- res
			}()
		}
	}

	wg.Wait()
	close(resCh)
	<-doneCh

	metrics.Close()
	printReport(&metrics)
	return validateSLI(&metrics)
}

func executeOperation(ctx context.Context, client *api.Client, roomIDs []uuid.UUID) (int, error) {
	roll := rand.Intn(100)

	switch {
	case roll < 95:
		roomID := roomIDs[rand.Intn(len(roomIDs))]
		offsetDays := rand.Intn(7)
		date := time.Now().AddDate(0, 0, offsetDays).UTC()

		res, err := client.RoomsRoomIdSlotsListGet(ctx, api.RoomsRoomIdSlotsListGetParams{
			RoomId: roomID,
			Date:   date,
		})
		if err != nil {
			return 0, err
		}
		switch res.(type) {
		case *api.RoomsRoomIdSlotsListGetOK:
			return 200, nil
		case *api.RoomsRoomIdSlotsListGetBadRequest:
			return 400, fmt.Errorf("bad request")
		case *api.RoomsRoomIdSlotsListGetNotFound:
			return 404, fmt.Errorf("room not found")
		default:
			return 500, fmt.Errorf("internal server error/doc mismatch")
		}

	case roll < 98:
		_, err := client.InfoGet(ctx)
		if err != nil {
			return 0, err
		}
		return 200, nil

	default:
		res, err := client.RoomsListGet(ctx)
		if err != nil {
			return 0, err
		}
		if _, ok := res.(*api.RoomsListGetOK); ok {
			return 200, nil
		}
		return 500, fmt.Errorf("internal server error")
	}
}

func printReport(metrics *vegeta.Metrics) {
	fmt.Println("\n=== Test Results ===")
	fmt.Printf("Requests: %d\n", metrics.Requests)
	fmt.Printf("Success Rate: %.4f%%\n", metrics.Success*100)
	fmt.Printf("Mean Latency: %v\n", metrics.Latencies.Mean)
	fmt.Printf("P95 Latency: %v\n", metrics.Latencies.P95)
	fmt.Printf("P99 Latency: %v\n", metrics.Latencies.P99)
	fmt.Printf("Max Latency: %v\n", metrics.Latencies.Max)

	fmt.Println("\n--- Status Codes ---")
	for code, count := range metrics.StatusCodes {
		fmt.Printf("%s: %d\n", code, count)
	}
}

func validateSLI(metrics *vegeta.Metrics) bool {
	fmt.Println("\n=== SLI Validation ===")

	successTarget := 0.999
	latencyTarget := 200 * time.Millisecond

	successPass := metrics.Success >= successTarget
	latencyPass := metrics.Latencies.P95 <= latencyTarget

	fmt.Printf("Success Rate: %.4f%% (target: >= %.3f%%) [%s]\n",
		metrics.Success*100, successTarget*100, status(successPass))
	fmt.Printf("P95 Latency: %v (target: <= %v) [%s]\n",
		metrics.Latencies.P95, latencyTarget, status(latencyPass))

	if successPass && latencyPass {
		fmt.Println("\n✓ All SLI targets met successfully")
		return true
	}
	fmt.Println("\n✗ SLI targets violated")
	return false
}

func status(pass bool) string {
	if pass {
		return "PASS"
	}
	return "FAIL"
}
