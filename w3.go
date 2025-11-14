package main

import (
	"log"
	"time"
	"golang.org/x/sys/windows/svc/mgr"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows"
)

const serviceName = "W3SVC"

func main() {
    // Continuous loop to check the service
    for {
        // 1. Connect and Open Service
        m, err := mgr.Connect()
        // ... (Could not open service)

        s, err := m.OpenService(serviceName)
        // ... (Error handling)

        // 2. Query Status
        status, err := s.Query()
        // ... (Error handling)
		
		config, err := s.Config()

        // 3. Check if Stopped and Start if needed
	if status.State == svc.Stopped {
		// Check if the service is currently disabled
		if config.StartType == windows.SERVICE_DISABLED {
			// 2. MUST change the StartType to Manual before starting
			log.Println("Service is Disabled. Setting StartType to Manual...")
			
			// Prepare the new configuration with StartType set to Manual (Demand Start)
			newConfig := config
			newConfig.StartType = windows.SERVICE_DEMAND_START 
			
			err = s.UpdateConfig(newConfig)
			if err != nil {
				log.Printf("Error updating config to Manual: %v", err)
				// Continue or return error
				return
			}
		}
		
		// 3. Now the service is either Manual or Automatic (and Stopped), so we can start it
		log.Println("Attempting to start W3SVC...")
		err = s.Start()
		if err != nil {
			log.Printf("Error starting service W3SVC: %v", err)
		} else {
			log.Println("W3SVC successfully started.")
		}
			} else {
				// log.Printf("Service %s is running. State: %v", serviceName, status.State)
			}
        
        // 4. Clean up and wait before checking again
        s.Close()
        m.Disconnect()
        time.Sleep(10 * time.Second) // Check every 10 seconds
    }
}