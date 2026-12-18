package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/jxcorra/peparse/internal/common"
	"github.com/jxcorra/peparse/internal/config"
	"github.com/jxcorra/peparse/internal/status"
	"github.com/jxcorra/peparse/internal/worker"
)

func main() {
	var period int
	flag.IntVar(&period, "period", 5000, "How often run parsing tasks in miliseconds")

	var numOfWorkers int
	flag.IntVar(&numOfWorkers, "workers", 10, "Number of parallel parse tasks")

	var configuration string
	flag.StringVar(&configuration, "configuration", "configuration.json", "Path to configuration json")

	flag.Parse()

	if period <= 0 || numOfWorkers <= 0 {
		panic("period and workers must be greater than zero")
	}

	file, err := os.Open(configuration)
	if err != nil {
		panic(fmt.Errorf("no such file %s", configuration))
	}
	defer func() { _ = file.Close() }()

	configData, err := io.ReadAll(file)
	if err != nil {
		panic(fmt.Errorf("data from file %s cannot be read", configuration))
	}

	resources, err := config.ParseConfiguration(configData)
	if err != nil {
		panic(err.Error())
	}

	tasks := make(chan common.ResourceConfig, numOfWorkers)
	output := make(chan common.Parsed, numOfWorkers)

	communication := config.NewCommunication(numOfWorkers)

	var wg sync.WaitGroup
	parameters := common.Parameters{
		Period:        period,
		NumOfWorkers:  numOfWorkers,
		Resources:     &resources,
		Tasks:         tasks,
		Output:        output,
		Communication: communication,
		Wg:            &wg,
	}

	signal.Notify(parameters.Communication.Signals, syscall.SIGINT, syscall.SIGTERM)

	wg.Add(1)
	go status.WatchTermination(parameters.Communication, &wg)

	worker.RunPeriodicTask(parameters)
	wg.Wait()
}
