package v2ray

import (
	"fmt"
	"net"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/mohae/deepcopy"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/coreObj"
	"github.com/v2rayA/v2rayA/kernel/iptables"
	"github.com/v2rayA/v2rayA/kernel/serverObj"
	"github.com/v2rayA/v2rayA/kernel/v2ray/where"
	"github.com/v2rayA/v2rayA/pkg/util/log"
)

func (t *Template) SetOutboundSockopt() {
	mark := 0x80
	//tos := 184
	for i := range t.Outbounds {
		if t.Outbounds[i].Protocol == "blackhole" || t.Outbounds[i].Protocol == "dns" {
			continue
		}
		if t.Outbounds[i].StreamSettings == nil {
			t.Outbounds[i].StreamSettings = new(coreObj.StreamSettings)
		}
		if t.Outbounds[i].StreamSettings.Sockopt == nil {
			t.Outbounds[i].StreamSettings.Sockopt = new(coreObj.Sockopt)
		}
		if t.Outbounds[i].Protocol == "freedom" && t.Outbounds[i].Tag == "direct" {
			t.Outbounds[i].Settings.DomainStrategy = "UseIP"
		}
		if t.Setting.TcpFastOpen != configure.Default {
			tmp := t.Setting.TcpFastOpen == configure.Yes
			t.Outbounds[i].StreamSettings.Sockopt.TCPFastOpen = &tmp
		}
		if t.Setting.MuxOn == configure.Yes && t.Outbounds[i].Protocol == "vmess" && t.Outbounds[i].Mux == nil {
			t.Outbounds[i].Mux = &coreObj.Mux{Enabled: true, Concurrency: t.Setting.Mux}
		}
		t.checkAndSetMark(&t.Outbounds[i], mark)
	}
}
func (t *Template) setDualStack() {
	const (
		tag4Suffix = "_ipv4"
		tag6Suffix = "_ipv6"
	)
	tagMap := make(map[string]struct{})
	inbounds6 := deepcopy.Copy(t.Inbounds).([]coreObj.Inbound)

	// Add ::1 twins for every inbound that listens on a 127.x loopback address.
	// Inbounds on 0.0.0.0 (LAN-shared) are not duplicated.
	// Special exclusions:
	//   transparent+Redirect  – kernel REDIRECT requires 0.0.0.0
	//   dns-in                – receives the 127.2.0.17 treatment below
	for i := range t.Inbounds {
		tag := t.Inbounds[i].Tag
		if tag == "transparent" && t.Setting.TransparentType == configure.TransparentRedirect {
			// https://ipset.netfilter.org/iptables-extensions.man.html#lbDK
			// REDIRECT rewrites the destination to the primary address of the incoming interface,
			// so the inbound must stay at 0.0.0.0.
			inbounds6[i].Tag = "THIS_IS_A_DROPPED_TAG"
			continue
		}
		if tag == "dns-in" {
			// Handled separately — skip generic duplication.
			inbounds6[i].Tag = "THIS_IS_A_DROPPED_TAG"
			continue
		}
		if t.Inbounds[i].Protocol == "tun-mips" {
			// One device, no listen address; a twin would open it twice.
			inbounds6[i].Tag = "THIS_IS_A_DROPPED_TAG"
			continue
		}
		if !strings.HasPrefix(t.Inbounds[i].Listen, "127.") {
			// 0.0.0.0 or other non-loopback address — no ::1 twin needed.
			inbounds6[i].Tag = "THIS_IS_A_DROPPED_TAG"
			continue
		}
		inbounds6[i].Listen = "::1"
		if tag != "" {
			tagMap[tag] = struct{}{}
			t.Inbounds[i].Tag += tag4Suffix
			inbounds6[i].Tag += tag6Suffix
		}
	}

	for i := len(inbounds6) - 1; i >= 0; i-- {
		if inbounds6[i].Tag == "THIS_IS_A_DROPPED_TAG" {
			inbounds6 = append(inbounds6[:i], inbounds6[i+1:]...)
		}
	}

	if iptables.IsIPv6Supported() {
		t.Inbounds = append(t.Inbounds, inbounds6...)
	}

	// Update routing rules with _ipv4/_ipv6 suffixes for duplicated inbounds.
	for i := range t.Routing.Rules {
		tag6 := make([]string, 0)
		for j, tag := range t.Routing.Rules[i].InboundTag {
			if _, ok := tagMap[tag]; ok {
				t.Routing.Rules[i].InboundTag[j] += tag4Suffix
				tag6 = append(tag6, tag+tag6Suffix)
			}
		}
		if v6supported := iptables.IsIPv6Supported(); len(tag6) > 0 && v6supported {
			t.Routing.Rules[i].InboundTag = append(t.Routing.Rules[i].InboundTag, tag6...)
		}
	}

	// dns-in special handling: always bind to 127.2.0.17 for split-routing local queries.
	// When PortSharing is on the inbound also stays on 0.0.0.0 for LAN DNS, so we add a
	// second copy at 127.2.0.17 with tag dns-in-local.
	for i := range t.Inbounds {
		if t.Inbounds[i].Tag != "dns-in" {
			continue
		}
		if !t.Setting.PortSharing {
			// PortSharing off: move the single dns-in inbound to loopback-only.
			t.Inbounds[i].Listen = "127.2.0.17"
		} else {
			// PortSharing on: keep 0.0.0.0 for LAN; also add a local copy.
			if couldListenLocalhost, e := CouldLocalDnsListen(); couldListenLocalhost && e != nil {
				// Port 53 is already in use on localhost; only listen on the special address.
				t.Inbounds[i].Listen = "127.2.0.17"
			} else {
				localDnsInbound := t.Inbounds[i]
				localDnsInbound.Listen = "127.2.0.17"
				localDnsInbound.Tag = "dns-in-local"
				t.Inbounds = append(t.Inbounds, localDnsInbound)
				// Add dns-in-local to any routing rule that references dns-in.
				for ri := range t.Routing.Rules {
					for _, rtag := range t.Routing.Rules[ri].InboundTag {
						if rtag == "dns-in" {
							t.Routing.Rules[ri].InboundTag = append(t.Routing.Rules[ri].InboundTag, "dns-in-local")
							break
						}
					}
				}
			}
		}
		break
	}
}
func (t *Template) setSendThrough() {
	for i := 0; i < len(t.Outbounds); i++ {
		outbound := &t.Outbounds[i]

		// Get server info for this outbound
		sInfo, exists := t.serverInfoMap[outbound.Tag]
		if !exists {
			continue
		}

		// Determine the appropriate local address
		sendThrough := t.getSendThroughForServer(sInfo)
		if sendThrough != "" {
			outbound.SendThrough = sendThrough
			log.Trace("[v2ray] Set sendThrough for %s: %s", outbound.Tag, sendThrough)
		}
	}
}

func (t *Template) getSendThroughForServer(sInfo *serverInfo) string {
	serverHost := sInfo.Info.GetHostname()

	// If connecting to plugin (localhost), use 127.0.0.1
	if sInfo.PluginPort > 0 {
		return "127.0.0.1"
	}

	// Check if server is IPv4 or IPv6
	if serverIP := net.ParseIP(serverHost); serverIP != nil {
		if serverIP.To4() != nil {
			// IPv4 server - use IPv4 local address
			if ip, err := GetBestLocalIP(false); err == nil {
				return ip.String()
			}
		} else {
			// IPv6 server - use IPv6 local address
			if ip, err := GetBestLocalIP(true); err == nil {
				return ip.String()
			}
			// Fallback to link-local IPv6 if no global address available
			if ip, err := GetLinkLocalIPv6(); err == nil {
				return ip.String()
			}
		}
	} else {
		// Domain name - prefer IPv4
		if ip, err := GetBestLocalIP(false); err == nil {
			return ip.String()
		}
	}

	return ""
}

// GetBestLocalIP returns the best local IP address, skipping TUN, loopback, and APIPA addresses
func resolveEffectiveBackend(obj serverObj.ServerObj, setting *configure.Setting) string {
	bg, ok := obj.(serverObj.BackendGetter)
	if !ok {
		return ""
	}
	nodeBackend := bg.GetBackend()
	if nodeBackend != "" {
		return nodeBackend
	}
	// Fall back to system setting
	switch obj.GetProtocol() {
	case "shadowsocks", "ss":
		return setting.SsBackend
	case "trojan", "trojan-go":
		return setting.TrojanBackend
	}
	return ""
}

// blockedNode stands in for a node of an automatic group that cannot be configured.
func blockedNode(tag string, err error) serverObj.Configuration {
	log.Warn("node %v is skipped: %v", tag, err)
	return serverObj.Configuration{
		CoreOutbound: coreObj.OutboundObject{Tag: tag, Protocol: "blackhole"},
		UDPSupport:   true,
	}
}

func (t *Template) resolveOutbounds(
	serverData *ServerData,
) (supportUDP map[string]bool, outboundTags []string, err error) {

	supportUDP = make(map[string]bool)
	t.serverInfoMap = make(map[string]*serverInfo)
	t.balancerGroups = nil
	type _outbound struct {
		weight   int
		outbound coreObj.OutboundObject
		balancer bool
	}
	serverInfo2Index := make(map[*serverInfo]int)
	for i := range serverData.ServerInfos {
		serverInfo2Index[&serverData.ServerInfos[i]] = i
	}
	// keep order with serverInfos
	outboundTags = make([]string, len(serverData.ServerInfos))
	var extraOutbounds []coreObj.OutboundObject
	var outbounds []_outbound
	setting := configure.GetSettingNotNil()
	groups := map[string]configure.OutboundSetting{}
	for _, name := range configure.GetOutbounds() {
		groups[name] = configure.GetOutboundSetting(name)
	}
	// A broken node that nobody picked must not stop the core.
	optionalFor := func(si *serverInfo) bool {
		for name, infos := range serverData.OutboundName2ServerInfos {
			if !slices.ContainsFunc(infos, func(other *serverInfo) bool {
				return other.Info == si.Info
			}) {
				continue
			}
			group := groups[name]
			if !group.AutoAdd || group.Selected == si.Info.ExportToURL() {
				return false
			}
		}
		return true
	}
	// Load balancing is a proxy-group concern. Build every group from the
	// outbound name instead of grouping by server object; the latter split a
	// group containing different servers into unrelated one-member balancers.
	for outboundName, sInfos := range serverData.OutboundName2ServerInfos {
		if len(sInfos) == 0 {
			continue
		}
		outboundSetting := serverData.OutboundName2Setting[outboundName]
		// A local per-group round-robin policy takes precedence. If it is off,
		// retain upstream native strategies from OutboundSetting.Type and expose
		// the group's members as a selector balancer with an explicit fallback.
		loadBalance := len(sInfos) > 1 && (outboundSetting.LoadBalanceEnabled || outboundSetting.Type.String() != "")
		groupTag := GroupWrapper(outboundName)

		if !loadBalance {
			// Preserve ordinary group behavior: only its first selected member is
			// active unless this group has explicitly enabled load balancing.
			// All members are still recorded in serverInfoMap so TUN exclusion
			// and snapshot IP collection see every node in the group.
			for _, si := range sInfos {
				t.serverInfoMap[si.Info.GetName()] = si
			}
			sInfo := sInfos[0]
			optional := optionalFor(sInfo)
			index := serverInfo2Index[sInfo]
			c, err := sInfo.Info.Configuration(serverObj.PriorInfo{
				Variant:     t.Variant,
				CoreVersion: t.CoreVersion,
				Tag:         outboundName,
				PluginPort:  sInfo.PluginPort,
				Backend:     resolveEffectiveBackend(sInfo.Info, setting),
			})
			if err != nil && !optional {
				return nil, nil, err
			}
			if err != nil {
				c = blockedNode(outboundName, err)
			}
			c.CoreOutbound.Optional = optional
			t.serverInfoMap[outboundName] = sInfo
			extraOutbounds = append(extraOutbounds, c.ExtraOutbounds...)
			outbounds = append(outbounds, _outbound{weight: index, outbound: c.CoreOutbound, balancer: false})
			outboundTags[index] = outboundName
			supportUDP[outboundName] = c.UDPSupport
			continue
		}

		var selector []string
		for _, sInfo := range sInfos {
			optional := optionalFor(sInfo)
			index := serverInfo2Index[sInfo]
			memberTag := fmt.Sprintf("%s_%d", groupTag, index)
			if !outboundSetting.LoadBalanceEnabled && outboundSetting.Type.String() != "" {
				memberTag = GroupWrapper(sInfo.Info.GetName())
			}
			c, err := sInfo.Info.Configuration(serverObj.PriorInfo{
				Variant:     t.Variant,
				CoreVersion: t.CoreVersion,
				Tag:         memberTag,
				PluginPort:  sInfo.PluginPort,
				Backend:     resolveEffectiveBackend(sInfo.Info, setting),
			})
			if err != nil && !optional {
				return nil, nil, err
			}
			if err != nil {
				c = blockedNode(memberTag, err)
			}
			c.CoreOutbound.Optional = optional
			t.serverInfoMap[memberTag] = sInfo
			extraOutbounds = append(extraOutbounds, c.ExtraOutbounds...)
			outbounds = append(outbounds, _outbound{weight: index, outbound: c.CoreOutbound, balancer: true})
			outboundTags[index] = memberTag
			selector = append(selector, memberTag)
			if existing, ok := supportUDP[groupTag]; !ok {
				supportUDP[groupTag] = c.UDPSupport
			} else if existing && !c.UDPSupport {
				supportUDP[groupTag] = false
			}
		}

		// A balancer is a routing object, not an outbound handler. Keep its
		// metadata separate so no invalid empty-protocol outbound is serialized.
		t.serverInfoMap[groupTag] = sInfos[0]
		t.balancerGroups = append(t.balancerGroups, balancerGroup{
			Tag:          groupTag,
			OutboundName: outboundName,
			Selector:     selector,
		})
	}
	sort.Slice(outbounds, func(i, j int) bool {
		return outbounds[i].weight < outbounds[j].weight
	})
	for _, v := range outbounds {
		t.Outbounds = append(t.Outbounds, v.outbound)
	}
	// An empty catalog must not make an automatic group fall through to direct.
	for _, name := range configure.GetOutbounds() {
		if groups[name].AutoAdd && len(serverData.OutboundName2ServerObjs[name]) == 0 {
			blocked := coreObj.OutboundObject{Tag: name, Protocol: "blackhole"}
			if name == configure.DefaultOutboundName {
				t.Outbounds = append([]coreObj.OutboundObject{blocked}, t.Outbounds...)
			} else {
				t.Outbounds = append(t.Outbounds, blocked)
			}
		}
	}
	t.Outbounds = append(t.Outbounds, coreObj.OutboundObject{
		Tag:      "direct",
		Protocol: "freedom",
	}, coreObj.OutboundObject{
		Tag:      "block",
		Protocol: "blackhole",
	})
	t.Outbounds = append(t.Outbounds, extraOutbounds...)
	return supportUDP, outboundTags, nil
}

func (t *Template) checkAndSetMark(o *coreObj.OutboundObject, mark int) {
	if !IsTransparentOn(t.Setting) {
		return
	}
	if o.StreamSettings == nil {
		o.StreamSettings = new(coreObj.StreamSettings)
	}
	if o.StreamSettings.Sockopt == nil {
		o.StreamSettings.Sockopt = new(coreObj.Sockopt)
	}
	o.StreamSettings.Sockopt.Mark = &mark
	// Where the mark means nothing to the kernel, the TUN needs the
	// core's sockets pinned to the physical interface instead.
	if iface := TunEgressInterfaceIfTun(t.Setting); iface != "" {
		o.StreamSettings.Sockopt.Interface = iface
	}
}

func (t *Template) InsertMappingOutbound(o serverObj.ServerObj, inboundPort string, udpSupport bool, pluginPort int, protocol string) (err error) {
	if t.CoreVersion == "" {
		t.Variant, t.CoreVersion, _ = where.GetV2rayServiceVersion()
	}
	c, err := o.Configuration(serverObj.PriorInfo{
		Variant:     t.Variant,
		CoreVersion: t.CoreVersion,
		Tag:         "outbound" + inboundPort,
		PluginPort:  pluginPort,
		Backend:     resolveEffectiveBackend(o, configure.GetSettingNotNil()),
	})
	if err != nil {
		return err
	}
	var mark = 0x80
	t.checkAndSetMark(&c.CoreOutbound, mark)
	t.Outbounds = append(t.Outbounds, c.CoreOutbound)
	t.Outbounds = append(t.Outbounds, c.ExtraOutbounds...)
	iPort, err := strconv.Atoi(inboundPort)
	if err != nil || iPort <= 0 {
		return fmt.Errorf("port of inbound must be a positive number with string type")
	}
	if protocol == "" {
		protocol = "socks"
	}
	t.Inbounds = append(t.Inbounds, coreObj.Inbound{
		Port:     iPort,
		Protocol: protocol,
		Listen:   "0.0.0.0",
		Sniffing: coreObj.Sniffing{
			Enabled:      false,
			DestOverride: []string{"http", "tls"},
		},
		Settings: &coreObj.InboundSettings{
			Auth: "noauth",
			UDP:  udpSupport,
		},
		Tag: "inbound" + inboundPort,
	})
	if t.Routing.DomainStrategy == "" {
		t.Routing.DomainStrategy = "IPOnDemand"
	}
	// Insert at the beginning
	tmp := make([]coreObj.RoutingRule, 1, len(t.Routing.Rules)+1)
	tmp[0] = coreObj.RoutingRule{
		Type:        "field",
		OutboundTag: "outbound" + inboundPort,
		InboundTag:  []string{"inbound" + inboundPort},
	}
	t.Routing.Rules = append(tmp, t.Routing.Rules...)
	return
}
