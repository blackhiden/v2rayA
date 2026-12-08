package v2ray

import (
	"net"
	"net/url"
	"time"

	"github.com/go-leo/slicex"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/coreObj"
	"github.com/v2rayA/v2rayA/kernel/v2ray/where"
	"github.com/v2rayA/v2rayA/pkg/util/log"
)

func (t *Template) SetAPI(serverData *ServerData) (port int, err error) {
	// find a valid port
	config := configure.GetPortsNotNil()
	if config.Api.Port != 0 {
		port = config.Api.Port
	} else {
		for {
			if l, err := net.Listen("tcp4", "127.0.0.1:0"); err == nil {
				port = l.Addr().(*net.TCPAddr).Port
				_ = l.Close()
				break
			}
			time.Sleep(30 * time.Millisecond)
		}
	}
	services := []string{
		"LoggerService",
		"StatsService",
	}
	services = slicex.Uniq(append(services, config.Api.Services...))
	// observatory
	if serverData != nil {
		t.setBalancerConfiguration(serverData, port)

		// Upstream supports native strategies for ordinary proxy groups. Keep
		// that path, but skip groups already managed by v2rayA's per-group
		// round-robin implementation to avoid duplicate balancer tags.
		localBalancerTags := make(map[string]bool)
		for _, group := range t.balancerGroups {
			localBalancerTags[group.Tag] = true
		}
		var upstreamBalancerTags []string
		for outbound, isGroup := range t.outNames() {
			if !isGroup || localBalancerTags[outbound] || localBalancerTags[GroupWrapper(outbound)] {
				continue
			}

			outboundSetting := serverData.OutboundName2Setting[outbound]
			strategy := outboundSetting.Type
			interval, err := time.ParseDuration(outboundSetting.ProbeInterval)
			if err != nil {
				log.Warn("observatory: %v", err)
				interval = 10 * time.Second
			}
			var selector []string
			for _, serverObj := range serverData.OutboundName2ServerObjs[outbound] {
				selector = append(selector, GroupWrapper(serverObj.GetName()))
			}
			if len(selector) == 0 {
				continue
			}
			fallback := "block"
			if len(selector) > 0 {
				fallback = selector[0]
			}

			t.Routing.Balancers = append(t.Routing.Balancers, coreObj.Balancer{
				Tag:         outbound,
				Selector:    selector,
				FallbackTag: fallback,
				Strategy: coreObj.BalancerStrategy{
					Type: strategy.String(),
				},
			})
			upstreamBalancerTags = append(upstreamBalancerTags, outbound)

			probeURL := outboundSetting.ProbeURL
			if _, err := url.Parse(probeURL); err != nil {
				log.Warn("observatory: %v", err)
				probeURL = "https://gstatic.com/generate_204"
			}
			if t.MultiObservatory == nil {
				t.MultiObservatory = &coreObj.MultiObservatory{}
			}
			t.MultiObservatory.Observers = append(t.MultiObservatory.Observers, coreObj.ObservatoryItem{
				Tag: outbound,
				Settings: coreObj.Observatory{
					SubjectSelector: selector,
					ProbeURL:        probeURL,
					ProbeInterval:   interval.String(),
				},
			})
		}
		if len(upstreamBalancerTags) > 0 && t.Variant == where.V2rayaCore {
			t.ApiCloses = append(t.ApiCloses, ObservatoryProducer(port, upstreamBalancerTags))
		}
	}
	t.API = &coreObj.APIObject{
		Tag:      "api-out",
		Services: services,
	}
	t.Stats = &struct{}{}
	if t.Policy == nil {
		t.Policy = &coreObj.Policy{}
	}
	t.Policy.System.StatsOutboundUplink = true
	t.Policy.System.StatsOutboundDownlink = true
	t.ApiCloses = append(t.ApiCloses, TrafficProducer(port))

	t.Inbounds = append(t.Inbounds, coreObj.Inbound{
		Port:     port,
		Protocol: "dokodemo-door",
		Listen:   "127.0.0.1",
		Settings: &coreObj.InboundSettings{
			Address: "127.0.0.1",
		},
		Tag: "api-in",
	})
	t.Routing.Rules = append(t.Routing.Rules, coreObj.RoutingRule{
		Type:        "field",
		InboundTag:  []string{"api-in"},
		OutboundTag: "api-out",
	})
	t.ApiPort = port
	return port, nil
}

// setBalancerConfiguration adds routing balancers and any strategy-specific
// observatory configuration for enabled proxy groups.
func (t *Template) setBalancerConfiguration(serverData *ServerData, apiPort int) {
	if serverData == nil {
		return
	}
	for _, group := range t.balancerGroups {
		groupTag := group.Tag
		selector := append([]string(nil), group.Selector...)
		if len(selector) == 0 {
			log.Warn("template_api: skipping balancer group %q because no server outbound tags were available", groupTag)
			continue
		}
		outboundName := group.OutboundName

		outboundSetting := serverData.OutboundName2Setting[outboundName]
		strategy := outboundSetting.LoadBalanceStrategy
		if !outboundSetting.LoadBalanceEnabled {
			strategy = outboundSetting.Type.String()
			if strategy == "" {
				strategy = configure.RoundRobin.String()
			}
		}

		fallbackTag := selector[0]
		balancerTag := groupTag
		observerTag := groupTag
		if !outboundSetting.LoadBalanceEnabled {
			balancerTag = outboundName
			observerTag = outboundName
			if servers := serverData.OutboundName2ServerObjs[outboundName]; len(servers) > 0 {
				fallbackTag = GroupWrapper(servers[0].GetName())
			}
		}
		t.Routing.Balancers = append(t.Routing.Balancers, coreObj.Balancer{
			Tag:         balancerTag,
			Selector:    selector,
			FallbackTag: fallbackTag,
			Strategy: coreObj.BalancerStrategy{
				Type: strategy,
			},
		})

		interval, err := time.ParseDuration(outboundSetting.ProbeInterval)
		if err != nil {
			log.Warn("observatory: invalid duration %q for outbound group %q (key %q), using default 10s: %v",
				outboundSetting.ProbeInterval, groupTag, outboundName, err)
			interval = 10 * time.Second
		}
		probeUrl := outboundSetting.ProbeURL
		if _, err := url.Parse(probeUrl); err != nil {
			log.Warn("observatory: invalid probe URL %q for outbound group %q (key %q), using default %q: %v",
				probeUrl, groupTag, outboundName, "https://gstatic.com/generate_204", err)
			probeUrl = "https://gstatic.com/generate_204"
		}

		// v2raya_core uses an explicit observer for native balancer strategies.
		if t.MultiObservatory == nil {
			t.MultiObservatory = &coreObj.MultiObservatory{}
		}
		t.MultiObservatory.Observers = append(t.MultiObservatory.Observers, coreObj.ObservatoryItem{
			Tag: observerTag,
			Settings: coreObj.Observatory{
				SubjectSelector: selector,
				ProbeURL:        probeUrl,
				ProbeInterval:   interval.String(),
			},
		})
	}
	if t.MultiObservatory != nil || t.Observatory != nil {
		// v2raya_core supports ObservatoryService via the v2ray-compat gRPC path.
		if t.Variant == where.V2rayaCore {
			var observatoryTags []string
			for _, group := range t.balancerGroups {
				outboundSetting := serverData.OutboundName2Setting[group.OutboundName]
				observatoryTags = append(observatoryTags, group.Tag)
				if !outboundSetting.LoadBalanceEnabled {
					observatoryTags[len(observatoryTags)-1] = group.OutboundName
				}
			}
			t.ApiCloses = append(t.ApiCloses, ObservatoryProducer(apiPort, observatoryTags))
		}
	}
}
