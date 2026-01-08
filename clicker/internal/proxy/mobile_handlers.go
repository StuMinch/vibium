package proxy

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/vibium/clicker/internal/appium"
)

func (r *Router) handleMobileMessage(session *MobileSession, msg string) {
	var cmd bidiCommand
	if err := json.Unmarshal([]byte(msg), &cmd); err != nil {
		fmt.Printf("[mobile] Failed to parse message: %v\n", err)
		return
	}

	switch cmd.Method {
	case "vibium:mobile:connect":
		r.handleMobileConnect(session, cmd)
	case "vibium:mobile:tap":
		r.handleMobileTap(session, cmd)
	case "vibium:mobile:type":
		r.handleMobileType(session, cmd)
	case "vibium:mobile:waitFor":
		r.handleMobileWaitFor(session, cmd)
	case "vibium:mobile:source":
		r.handleMobileSource(session, cmd)
	case "vibium:mobile:location":
		r.handleMobileLocation(session, cmd)
	case "vibium:mobile:actions":
		r.handleMobileActions(session, cmd)
	case "vibium:mobile:quit":
		r.handleMobileQuit(session, cmd)
	default:
		r.sendErrorMobile(session, cmd.ID, fmt.Errorf("unknown method: %s", cmd.Method))
	}
}

func (r *Router) handleMobileConnect(session *MobileSession, cmd bidiCommand) {
	url, _ := cmd.Params["url"].(string)
	caps, _ := cmd.Params["capabilities"].(map[string]interface{})

	if url == "" {
		r.sendErrorMobile(session, cmd.ID, fmt.Errorf("url is required"))
		return
	}

	client := appium.NewClient(url)
	session.AppiumClient = client

	sessionID, err := client.StartSession(caps)
	if err != nil {
		r.sendErrorMobile(session, cmd.ID, fmt.Errorf("failed to start session: %w", err))
		return
	}

	r.sendSuccessMobile(session, cmd.ID, map[string]string{"sessionId": sessionID})
}

func (r *Router) handleMobileTap(session *MobileSession, cmd bidiCommand) {
	r.ensureMobileSession(session, cmd.ID, func() error {
		selector, _ := cmd.Params["selector"].(string)
		strategy, _ := cmd.Params["strategy"].(string)

		if strategy == "" {
			strategy = "accessibility id"
		}

		elementID, err := session.AppiumClient.FindElement(strategy, selector)
		if err != nil {
			return err
		}

		return session.AppiumClient.ClickElement(elementID)
	})
}

func (r *Router) handleMobileType(session *MobileSession, cmd bidiCommand) {
	r.ensureMobileSession(session, cmd.ID, func() error {
		selector, _ := cmd.Params["selector"].(string)
		text, _ := cmd.Params["text"].(string)
		strategy, _ := cmd.Params["strategy"].(string)

		if strategy == "" {
			strategy = "accessibility id"
		}

		elementID, err := session.AppiumClient.FindElement(strategy, selector)
		if err != nil {
			return err
		}

		return session.AppiumClient.TypeElement(elementID, text)
	})
}

func (r *Router) handleMobileWaitFor(session *MobileSession, cmd bidiCommand) {
	deadline := time.Now().Add(10 * time.Second)
	if timeoutMs, ok := cmd.Params["timeout"].(float64); ok && timeoutMs > 0 {
		deadline = time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	}

	selector, _ := cmd.Params["selector"].(string)
	strategy, _ := cmd.Params["strategy"].(string)

	if strategy == "" {
		strategy = "accessibility id"
	}

	if session.AppiumClient == nil {
		r.sendErrorMobile(session, cmd.ID, fmt.Errorf("session not started"))
		return
	}

	go func() {
		for {
			_, err := session.AppiumClient.FindElement(strategy, selector)
			if err == nil {
				r.sendSuccessMobile(session, cmd.ID, map[string]bool{"found": true})
				return
			}

			if time.Now().After(deadline) {
				r.sendErrorMobile(session, cmd.ID, fmt.Errorf("timeout waiting for element"))
				return
			}

			time.Sleep(500 * time.Millisecond)
		}
	}()
}

func (r *Router) handleMobileSource(session *MobileSession, cmd bidiCommand) {
	if session.AppiumClient == nil {
		r.sendErrorMobile(session, cmd.ID, fmt.Errorf("session not started"))
		return
	}

	source, err := session.AppiumClient.GetPageSource()
	if err != nil {
		r.sendErrorMobile(session, cmd.ID, err)
		return
	}

	r.sendSuccessMobile(session, cmd.ID, map[string]string{"source": source})
}

func (r *Router) handleMobileLocation(session *MobileSession, cmd bidiCommand) {
	r.ensureMobileSession(session, cmd.ID, func() error {
		lat, _ := cmd.Params["latitude"].(float64)
		lon, _ := cmd.Params["longitude"].(float64)
		alt, _ := cmd.Params["altitude"].(float64)

		return session.AppiumClient.SetLocation(lat, lon, alt)
	})
}

func (r *Router) handleMobileActions(session *MobileSession, cmd bidiCommand) {
	r.ensureMobileSession(session, cmd.ID, func() error {
		// cmd.Params is { "actions": [...] } which is exactly what PerformActions expects
		return session.AppiumClient.PerformActions(cmd.Params)
	})
}

func (r *Router) handleMobileQuit(session *MobileSession, cmd bidiCommand) {
	if session.AppiumClient != nil {
		session.AppiumClient.Quit()
	}
	r.sendSuccessMobile(session, cmd.ID, map[string]bool{"quit": true})
}

// Helpers

func (r *Router) ensureMobileSession(session *MobileSession, id int, op func() error) {
	if session.AppiumClient == nil {
		r.sendErrorMobile(session, id, fmt.Errorf("session not started"))
		return
	}

	if err := op(); err != nil {
		r.sendErrorMobile(session, id, err)
		return
	}

	r.sendSuccessMobile(session, id, map[string]bool{"success": true})
}

func (r *Router) sendSuccessMobile(session *MobileSession, id int, result interface{}) {
	resp := bidiResponse{ID: id, Type: "success", Result: result}
	data, _ := json.Marshal(resp)
	session.Client.Send(string(data))
}

func (r *Router) sendErrorMobile(session *MobileSession, id int, err error) {
	resp := bidiResponse{
		ID:   id,
		Type: "error",
		Error: &bidiError{
			Error:   "mobile_error",
			Message: err.Error(),
		},
	}
	data, _ := json.Marshal(resp)
	session.Client.Send(string(data))
}
