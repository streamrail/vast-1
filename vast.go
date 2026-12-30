// Package vast implements IAB VAST 3.0 specification http://www.iab.net/media/file/VASTv3.0.pdf
package vast

import (
	"encoding/xml"
	"strings"

	"github.com/pkg/errors"
)

const (
	WrapperCreativeType = "w"
	VastCreativeType    = "v"
	VpaidCreativeType   = "vp"
)

// MarshalXML writes the document with an XML header. Newlines and tabs inside CDATA and text are kept.
func (v *VAST) MarshalXML() ([]byte, error) {
	v.formatVastStrings()

	data, err := xml.Marshal(v)
	if err != nil {
		return nil, err
	}

	return append([]byte(xml.Header), data...), nil
}

func (v *VAST) GetMediaFile() (*MediaFile, string) {
	if len(v.Ads) == 0 {
		return nil, ""
	}
	for _, ad := range v.Ads {
		if ad.InLine == nil {
			return nil, ""
		}
		inline := ad.InLine
		for _, creative := range inline.Creatives {
			if creative.Linear != nil {
				linear := creative.Linear
				for i := range linear.MediaFiles {
					return &linear.MediaFiles[i], linear.Duration
				}
			}
		}
	}
	return nil, ""
}

func (v *VAST) GetClickTroughURL() string {
	if len(v.Ads) == 0 {
		return ""
	}
	for _, ad := range v.Ads {
		if ad.InLine == nil {
			continue
		}
		inline := ad.InLine
		for _, creative := range inline.Creatives {
			linear := creative.Linear
			if linear == nil {
				continue
			}
			vc := linear.VideoClicks
			if vc == nil {
				continue
			}
			clickThrough := vc.ClickThroughs
			for _, ct := range clickThrough {
				if uri := ct.URI; uri != "" {
					return uri
				}
			}
		}
	}
	return ""
}

func (v *VAST) RemovePixels() {
	v.Errors = nil
	for _, ad := range v.Ads {
		if inline := ad.InLine; inline != nil {
			inline.Impressions = nil
			inline.Error = nil
			for i := range inline.Creatives {
				cr := &inline.Creatives[i]
				if linear := cr.Linear; linear != nil {
					linear.TrackingEvents = nil
				}
				if ca := cr.CompanionAds; ca != nil {
					for c := range ca.Companions {
						ca.Companions[c].TrackingEvents = nil
					}
				}
			}
		}
	}
}

func (v *VAST) GetVastType() (string, error) {
	ads := v.Ads
	if len(ads) == 0 {
		return "", errors.New("empty Ads attribute")
	}
	ad := ads[0]

	if wrapper := ad.Wrapper; wrapper != nil && wrapper.VASTAdTagURI.CDATA != "" {
		return WrapperCreativeType, nil
	}
	inLine := ad.InLine
	if inLine == nil {
		return "", errors.New("empty InLine attribute")
	}
	creatives := inLine.Creatives
	if len(creatives) == 0 {
		return "", errors.New("empty Creative attribute")
	}
	linear := creatives[0].Linear
	if linear == nil {
		return "", errors.New("empty Linear attribute")
	}
	mediafiles := linear.MediaFiles
	if len(mediafiles) == 0 {
		return "", errors.New("empty MediaFiles attribute")
	}
	if strings.EqualFold(mediafiles[0].APIFramework, "VPAID") {
		return VpaidCreativeType, nil
	}
	return VastCreativeType, nil
}

// FromXML parses a VAST document. Newlines and tabs inside CDATA and text are kept; only layout
// whitespace is removed: whitespace-only text between tags and whitespace at the edges of text.
func FromXML(xmlStr []byte) (*VAST, error) {
	var v VAST
	if err := xml.Unmarshal(trimLayout(xmlStr), &v); err != nil {
		return nil, err
	}

	return &v, nil
}

// VAST is the root <VAST> tag
type VAST struct {
	// The version of the VAST spec (should be either "2.0" or "3.0")
	Version string `xml:"version,attr"`
	// One or more Ad elements. Advertisers and video content publishers may
	// associate an <Ad> element with a line item video ad defined in contract
	// documentation, usually an insertion order. These line item ads typically
	// specify the creative to display, price, delivery schedule, targeting,
	// and so on.
	Ads []Ad `xml:"Ad"`
	// Contains a URI to a tracking resource that the video player should request
	// upon receiving a “no ad” response
	Errors []string `xml:"Error"`
	// Defaults for media file's width/height attributes in case they're "0" or empty
	mediaFileDefaultWidth  int
	mediaFileDefaultHeight int
}

// Ad represent an <Ad> child tag in a VAST document
//
// Each <Ad> contains a single <InLine> element or <Wrapper> element (but never both).
type Ad struct {
	// An ad server-defined identifier string for the ad
	ID string `xml:"id,attr,omitempty"`
	// A number greater than zero (0) that identifies the sequence in which
	// an ad should play; all <Ad> elements with sequence values are part of
	// a pod and are intended to be played in sequence
	Sequence int `xml:"sequence,attr,omitempty"`
	// VAST 4: "video", "audio" or "hybrid".
	AdType string `xml:"adType,attr,omitempty"`
	// VAST 4.1, kept verbatim.
	ConditionalAd string   `xml:"conditionalAd,attr,omitempty"`
	InLine        *InLine  `xml:",omitempty"`
	Wrapper       *Wrapper `xml:",omitempty"`
}

// CDATAString ...
type CDATAString struct {
	CDATA string `xml:",cdata"`
}

// InLine is a vast <InLine> ad element containing actual ad definition
//
// The last ad server in the ad supply chain serves an <InLine> element.
// Within the nested elements of an <InLine> element are all the files and
// URIs necessary to display the ad.
type InLine struct {
	// The name of the ad server that returned the ad
	AdSystem *AdSystem
	// The common name of the ad
	AdTitle *AdTitle
	// VAST 4 identifier of this ad serving instance.
	AdServingID string `xml:"AdServingId,omitempty"`
	// VAST 4 ad categories.
	Categories []Category `xml:"Category,omitempty"`

	// One or more URIs that directs the video player to a tracking resource file that the
	// video player should request when the first frame of the ad is displayed
	Impressions []Impression `xml:"Impression"`
	// VAST 4 viewability trackers.
	ViewableImpression *ViewableImpression `xml:",omitempty"`
	// The container for one or more <Creative> elements
	Creatives []Creative `xml:"Creatives>Creative"`
	// A string value that provides a longer description of the ad.
	Description string `xml:",omitempty"`
	// The name of the advertiser as defined by the ad serving party.
	// This element can be used to prevent displaying ads with advertiser
	// competitors. Ad serving parties and publishers should identify how
	// to interpret values provided within this element. As with any optional
	// elements, the video player is not required to support it.
	Advertiser string `xml:",omitempty"`
	// A URI to a survey vendor that could be the survey, a tracking pixel,
	// or anything to do with the survey. Multiple survey elements can be provided.
	// A type attribute is available to specify the MIME type being served.
	// For example, the attribute might be set to type=”text/javascript”.
	// Surveys can be dynamically inserted into the VAST response as long as
	// cross-domain issues are avoided.
	Survey *Survey `xml:",omitempty"`
	// A URI representing an error-tracking pixel; this element can occur multiple
	// times.
	Error []Error `xml:",omitempty"`
	// Provides a value that represents a price that can be used by real-time bidding
	// (RTB) systems. VAST is not designed to handle RTB since other methods exist,
	// but this element is offered for custom solutions if needed.
	Pricing *Pricing `xml:",omitempty"`
	// VAST 4 cache lifetime in seconds, kept verbatim.
	Expires string `xml:",omitempty"`
	// XML node for custom extensions, as defined by the ad server. When used, a
	// custom element should be nested under <Extensions> to help separate custom
	// XML elements from VAST elements. The following example includes a custom
	// xml element within the Extensions element.
	Extensions      *Extensions      `xml:",omitempty"`
	AdVerifications *AdVerifications `xml:",omitempty"`
}

type Error struct {
	URI string `xml:",cdata"`
}

// Impression is a URI that directs the video player to a tracking resource file that
// the video player should request when the first frame of the ad is displayed
type Impression struct {
	ID  string `xml:"id,attr,omitempty"`
	URI string `xml:",cdata"`
}

// Pricing provides a value that represents a price that can be used by real-time
// bidding (RTB) systems. VAST is not designed to handle RTB since other methods
// exist,  but this element is offered for custom solutions if needed.
type Pricing struct {
	// Identifies the pricing model as one of "cpm", "cpc", "cpe" or "cpv".
	Model string `xml:"model,attr,omitempty"`
	// The 3 letter ISO-4217 currency symbol that identifies the currency of
	// the value provided
	Currency string `xml:"currency,attr,omitempty"`
	// If the value provided is to be obfuscated/encoded, publishers and advertisers
	// must negotiate the appropriate mechanism to do so. When included as part of
	// a VAST Wrapper in a chain of Wrappers, only the value offered in the first
	// Wrapper need be considered.
	Value string `xml:",chardata"`
}

// Wrapper element contains a URI reference to a vendor ad server (often called
// a third party ad server). The destination ad server either provides the ad
// files within a VAST <InLine> ad element or may provide a secondary Wrapper
// ad, pointing to yet another ad server. Eventually, the final ad server in
// the ad supply chain must contain all the necessary files needed to display
// the ad.
type Wrapper struct {
	// VAST 4 wrapper attributes, kept verbatim.
	FollowAdditionalWrappers string `xml:"followAdditionalWrappers,attr,omitempty"`
	AllowMultipleAds         string `xml:"allowMultipleAds,attr,omitempty"`
	FallbackOnNoAd           string `xml:"fallbackOnNoAd,attr,omitempty"`
	// The name of the ad server that returned the ad
	AdSystem *AdSystem
	// URL of ad tag of downstream Secondary Ad Server
	VASTAdTagURI CDATAString
	// One or more URIs that directs the video player to a tracking resource file that the
	// video player should request when the first frame of the ad is displayed
	Impressions []Impression `xml:"Impression"`
	// A URI representing an error-tracking pixel; this element can occur multiple
	// times.
	Error []Error `xml:",omitempty"`
	//
	Pricing *Pricing `xml:",omitempty"`
	// VAST 4 viewability trackers.
	ViewableImpression *ViewableImpression `xml:",omitempty"`
	// The container for one or more <Creative> elements
	Creatives []CreativeWrapper `xml:"Creatives>Creative"`
	// XML node for custom extensions, as defined by the ad server. When used, a
	// custom element should be nested under <Extensions> to help separate custom
	// XML elements from VAST elements. The following example includes a custom
	// xml element within the Extensions element.
	Extensions      *Extensions      `xml:",omitempty"`
	AdVerifications *AdVerifications `xml:",omitempty"`
	// VAST 4.1 categories the downstream ad must not have.
	BlockedAdCategories []Category `xml:",omitempty"`
}

// AdSystem contains information about the system that returned the ad
type AdSystem struct {
	Version string `xml:"version,attr,omitempty"`
	Name    string `xml:",cdata"`
}

type AdTitle struct {
	Name string `xml:",cdata"`
}

// Creative is a file that is part of a VAST ad.
type Creative struct {
	// An ad server-defined identifier for the creative
	ID string `xml:"id,attr,omitempty"`
	// The preferred order in which multiple Creatives should be displayed
	Sequence int `xml:"sequence,attr,omitempty"`
	// Identifies the ad with which the creative is served
	AdID string `xml:"AdID,attr,omitempty"`
	// The spec's adId attribute (AdID above matches the non-standard "AdID").
	SpecAdID string `xml:"adId,attr,omitempty"`
	// The technology used for any included API
	APIFramework string `xml:"apiFramework,attr,omitempty"`
	// VAST 4 creative identifiers.
	UniversalAdIDs []UniversalAdID `xml:"UniversalAdId,omitempty"`
	// If present, defines a linear creative
	Linear *Linear `xml:",omitempty"`
	// If defined, defins companions creatives
	CompanionAds *CompanionAds `xml:",omitempty"`
	// If defined, defins non linear creatives
	NonLinearAds *NonLinearAds `xml:",omitempty"`
	// VAST 4 creative-level extensions.
	CreativeExtensions *CreativeExtensions `xml:",omitempty"`
}

// CompanionAds contains companions creatives
type CompanionAds struct {
	// Provides information about which companion creative to display.
	// All means that the player must attempt to display all. Any means the player
	// must attempt to play at least one. None means all companions are optional
	Required   string      `xml:"required,attr,omitempty"`
	Companions []Companion `xml:"Companion,omitempty"`
}

// NonLinearAds contains non linear creatives
type NonLinearAds struct {
	TrackingEvents []Tracking `xml:"TrackingEvents>Tracking,omitempty"`
	// Non linear creatives
	NonLinears []NonLinear `xml:"NonLinear,omitempty"`
}

// CreativeWrapper defines wrapped creative's parent trackers
type CreativeWrapper struct {
	// An ad server-defined identifier for the creative
	ID string `xml:"id,attr,omitempty"`
	// The preferred order in which multiple Creatives should be displayed
	Sequence int `xml:"sequence,attr,omitempty"`
	// Identifies the ad with which the creative is served
	AdID string `xml:"AdID,attr,omitempty"`
	// The spec's adId attribute.
	SpecAdID string `xml:"adId,attr,omitempty"`
	// The technology used for any included API
	APIFramework string `xml:"apiFramework,attr,omitempty"`
	// VAST 4 creative identifiers.
	UniversalAdIDs []UniversalAdID `xml:"UniversalAdId,omitempty"`
	// If present, defines a linear creative
	Linear *LinearWrapper `xml:",omitempty"`
	// If defined, defins companions creatives
	CompanionAds *CompanionAdsWrapper `xml:"CompanionAds,omitempty"`
	// If defined, defines non linear creatives
	NonLinearAds *NonLinearAdsWrapper `xml:"NonLinearAds,omitempty"`
	// VAST 4 creative-level extensions.
	CreativeExtensions *CreativeExtensions `xml:",omitempty"`
}

// CompanionAdsWrapper contains companions creatives in a wrapper
type CompanionAdsWrapper struct {
	// Provides information about which companion creative to display.
	// All means that the player must attempt to display all. Any means the player
	// must attempt to play at least one. None means all companions are optional
	Required   string             `xml:"required,attr,omitempty"`
	Companions []CompanionWrapper `xml:"Companion,omitempty"`
}

// NonLinearAdsWrapper contains non linear creatives in a wrapper
type NonLinearAdsWrapper struct {
	TrackingEvents []Tracking `xml:"TrackingEvents>Tracking,omitempty"`
	// Non linear creatives
	NonLinears []NonLinearWrapper `xml:"NonLinear,omitempty"`
}

// Linear is the most common type of video advertisement trafficked in the
// industry is a “linear ad”, which is an ad that displays in the same area
// as the content but not at the same time as the content. In fact, the video
// player must interrupt the content before displaying a linear ad.
// Linear ads are often displayed right before the video content plays.
// This ad position is called a “pre-roll” position. For this reason, a linear
// ad is often called a “pre-roll.”
type Linear struct {
	// To specify that a Linear creative can be skipped, the ad server must
	// include the skipoffset attribute in the <Linear> element. The value
	// for skipoffset is a time value in the format HH:MM:SS or HH:MM:SS.mmm
	// or a percentage in the format n%. The .mmm value in the time offset
	// represents milliseconds and is optional. This skipoffset value
	// indicates when the skip control should be provided after the creative
	// begins playing.
	SkipOffset *Offset `xml:"skipoffset,attr,omitempty"`
	// Duration in standard time format, hh:mm:ss
	Duration       string
	AdParameters   *AdParameters `xml:",omitempty"`
	Icons          *Icons        `xml:",omitempty"`
	TrackingEvents []Tracking    `xml:"TrackingEvents>Tracking,omitempty"`
	VideoClicks    *VideoClicks  `xml:",omitempty"`
	MediaFiles     []MediaFile   `xml:"MediaFiles>MediaFile,omitempty"`
	// VAST 4 MediaFiles children.
	Mezzanines               []Mezzanine               `xml:"MediaFiles>Mezzanine,omitempty"`
	InteractiveCreativeFiles []InteractiveCreativeFile `xml:"MediaFiles>InteractiveCreativeFile,omitempty"`
	ClosedCaptionFiles       *ClosedCaptionFiles       `xml:"MediaFiles>ClosedCaptionFiles,omitempty"`
	CreativeExtensions       *CreativeExtensions       `xml:",omitempty"`
}

// LinearWrapper defines a wrapped linear creative
type LinearWrapper struct {
	// Time after which the ad can be skipped; carried through a wrapper chain.
	SkipOffset         *Offset             `xml:"skipoffset,attr,omitempty"`
	Icons              *Icons              `xml:",omitempty"`
	TrackingEvents     []Tracking          `xml:"TrackingEvents>Tracking,omitempty"`
	VideoClicks        *VideoClicks        `xml:",omitempty"`
	CreativeExtensions *CreativeExtensions `xml:",omitempty"`
}

// Companion defines a companion ad
type Companion struct {
	// Optional identifier
	ID string `xml:"id,attr,omitempty"`
	// Pixel dimensions of companion slot.
	Width int `xml:"width,attr"`
	// Pixel dimensions of companion slot.
	Height int `xml:"height,attr"`
	// Pixel dimensions of the companion asset.
	AssetWidth int `xml:"assetWidth,attr"`
	// Pixel dimensions of the companion asset.
	AssetHeight int `xml:"assetHeight,attr"`
	// Pixel dimensions of expanding companion ad when in expanded state.
	ExpandedWidth int `xml:"expandedWidth,attr"`
	// Pixel dimensions of expanding companion ad when in expanded state.
	ExpandeHeight int `xml:"expandedHeight,attr"`
	// The apiFramework defines the method to use for communication with the companion.
	APIFramework string `xml:"apiFramework,attr,omitempty"`
	// Used to match companion creative to publisher placement areas on the page.
	AdSlotID string `xml:"adSlotId,attr,omitempty"`
	// Pixel ratio the companion was designed for.
	PxRatio string `xml:"pxratio,attr,omitempty"`
	// VAST 4.1: "default", "end-card" or "concurrent".
	RenderingMode string `xml:"renderingMode,attr,omitempty"`
	// URL to open as destination page when user clicks on the the companion banner ad.
	CompanionClickThrough  *CompanionClickThrough    `xml:",omitempty"`
	CompanionClickTracking []*CompanionClickTracking `xml:",omitempty"`
	// Alt text to be displayed when companion is rendered in HTML environment.
	AltText string `xml:",omitempty"`
	// The creativeView should always be requested when present. For Companions
	// creativeView is the only supported event.
	TrackingEvents []Tracking `xml:"TrackingEvents>Tracking,omitempty"`
	// Data to be passed into the companion ads. The apiFramework defines the method
	// to use for communication (e.g. “FlashVar”)
	AdParameters *AdParameters `xml:",omitempty"`
	// URL to a static file, such as an image or SWF file
	StaticResources []StaticResource `xml:"StaticResource,omitempty"`
	// URL source for an IFrame to display the companion element
	IFrameResources []string `xml:"IFrameResource,omitempty"`
	// HTML to display the companion element
	HTMLResources []HTMLResource `xml:"HTMLResource,omitempty"`
	// Extensions
	CreativeExtensions *CreativeExtensions `xml:",omitempty"`
}

// CompanionWrapper defines a companion ad in a wrapper
type CompanionWrapper struct {
	// Optional identifier
	ID string `xml:"id,attr,omitempty"`
	// Pixel dimensions of companion slot.
	Width int `xml:"width,attr"`
	// Pixel dimensions of companion slot.
	Height int `xml:"height,attr"`
	// Pixel dimensions of the companion asset.
	AssetWidth int `xml:"assetWidth,attr"`
	// Pixel dimensions of the companion asset.
	AssetHeight int `xml:"assetHeight,attr"`
	// Pixel dimensions of expanding companion ad when in expanded state.
	ExpandedWidth int `xml:"expandedWidth,attr"`
	// Pixel dimensions of expanding companion ad when in expanded state.
	ExpandeHeight int `xml:"expandedHeight,attr"`
	// The apiFramework defines the method to use for communication with the companion.
	APIFramework string `xml:"apiFramework,attr,omitempty"`
	// Used to match companion creative to publisher placement areas on the page.
	AdSlotID string `xml:"adSlotId,attr,omitempty"`
	// Pixel ratio the companion was designed for.
	PxRatio string `xml:"pxratio,attr,omitempty"`
	// VAST 4.1: "default", "end-card" or "concurrent".
	RenderingMode string `xml:"renderingMode,attr,omitempty"`
	// URL to open as destination page when user clicks on the the companion banner ad.
	CompanionClickThrough string `xml:",omitempty"`
	// URLs to ping when user clicks on the the companion banner ad.
	CompanionClickTracking []*CompanionClickTracking `xml:",omitempty"`
	// Alt text to be displayed when companion is rendered in HTML environment.
	AltText string `xml:",omitempty"`
	// The creativeView should always be requested when present. For Companions
	// creativeView is the only supported event.
	TrackingEvents []Tracking `xml:"TrackingEvents>Tracking,omitempty"`
	// Data to be passed into the companion ads. The apiFramework defines the method
	// to use for communication (e.g. “FlashVar”)
	AdParameters *AdParameters `xml:",omitempty"`
	// URL to a static file, such as an image or SWF file
	StaticResources []StaticResource `xml:"StaticResource,omitempty"`
	// URL source for an IFrame to display the companion element
	IFrameResources []string `xml:"IFrameResource,omitempty"`
	// HTML to display the companion element
	HTMLResources      []HTMLResource      `xml:"HTMLResource,omitempty"`
	CreativeExtensions *CreativeExtensions `xml:",omitempty"`
}

// NonLinear defines a non linear ad
type NonLinear struct {
	// Optional identifier
	ID string `xml:"id,attr,omitempty"`
	// Pixel dimensions of companion.
	Width int `xml:"width,attr"`
	// Pixel dimensions of companion.
	Height int `xml:"height,attr"`
	// Pixel dimensions of expanding nonlinear ad when in expanded state.
	ExpandedWidth int `xml:"expandedWidth,attr"`
	// Pixel dimensions of expanding nonlinear ad when in expanded state.
	ExpandeHeight int `xml:"expandedHeight,attr"`
	// Whether it is acceptable to scale the image.
	Scalable bool `xml:"scalable,attr,omitempty"`
	// Whether the ad must have its aspect ratio maintained when scales.
	MaintainAspectRatio bool `xml:"maintainAspectRatio,attr,omitempty"`
	// Suggested duration to display non-linear ad, typically for animation to complete.
	// Expressed in standard time format hh:mm:ss.
	MinSuggestedDuration *Duration `xml:"minSuggestedDuration,attr,omitempty"`
	// The apiFramework defines the method to use for communication with the nonlinear element.
	APIFramework string `xml:"apiFramework,attr,omitempty"`
	// URLs to ping when user clicks on the the non-linear ad.
	NonLinearClickTracking []NonLinearClickTracking `xml:",omitempty"`
	// URL to open as destination page when user clicks on the non-linear ad unit.
	NonLinearClickThrough string `xml:",omitempty"`
	// Data to be passed into the video ad.
	AdParameters *AdParameters `xml:",omitempty"`
	// URL to a static file, such as an image or SWF file
	StaticResources []StaticResource `xml:"StaticResource,omitempty"`
	// URL source for an IFrame to display the companion element
	IFrameResources []string `xml:"IFrameResource,omitempty"`
	// HTML to display the companion element
	HTMLResources      []HTMLResource      `xml:"HTMLResource,omitempty"`
	CreativeExtensions *CreativeExtensions `xml:",omitempty"`
}

// NonLinearWrapper defines a non linear ad in a wrapper
type NonLinearWrapper struct {
	// Optional identifier
	ID string `xml:"id,attr,omitempty"`
	// Pixel dimensions of companion.
	Width int `xml:"width,attr"`
	// Pixel dimensions of companion.
	Height int `xml:"height,attr"`
	// Pixel dimensions of expanding nonlinear ad when in expanded state.
	ExpandedWidth int `xml:"expandedWidth,attr"`
	// Pixel dimensions of expanding nonlinear ad when in expanded state.
	ExpandeHeight int `xml:"expandedHeight,attr"`
	// Whether it is acceptable to scale the image.
	Scalable bool `xml:"scalable,attr,omitempty"`
	// Whether the ad must have its aspect ratio maintained when scales.
	MaintainAspectRatio bool `xml:"maintainAspectRatio,attr,omitempty"`
	// Suggested duration to display non-linear ad, typically for animation to complete.
	// Expressed in standard time format hh:mm:ss.
	MinSuggestedDuration *Duration `xml:"minSuggestedDuration,attr,omitempty"`
	// The apiFramework defines the method to use for communication with the nonlinear element.
	APIFramework string `xml:"apiFramework,attr,omitempty"`
	// The creativeView should always be requested when present.
	TrackingEvents []Tracking `xml:"TrackingEvents>Tracking,omitempty"`
	// URLs to ping when user clicks on the the non-linear ad.
	NonLinearClickTracking []NonLinearClickTracking `xml:",omitempty"`
	CreativeExtensions     *CreativeExtensions      `xml:",omitempty"`
}

// Icon represents advertising industry initiatives like AdChoices.
// Icons is the container of a linear creative's icons. A pointer, so no empty <Icons> is written.
type Icons struct {
	Icons []Icon `xml:"Icon"`
}

type Icon struct {
	// The program represented in the icon, e.g. "AdChoices"
	Program string `xml:"program,attr,omitempty"`
	Width   int    `xml:"width,attr,omitempty"`
	Height  int    `xml:"height,attr,omitempty"`
	// "left", "right" or a pixel offset
	XPosition string `xml:"xPosition,attr,omitempty"`
	// "top", "bottom" or a pixel offset
	YPosition string `xml:"yPosition,attr,omitempty"`
	// Start time relative to the ad, in HH:MM:SS(.mmm)
	Offset *Offset `xml:"offset,attr,omitempty"`
	// Display time, in HH:MM:SS(.mmm)
	Duration     string `xml:"duration,attr,omitempty"`
	APIFramework string `xml:"apiFramework,attr,omitempty"`
	PxRatio      string `xml:"pxratio,attr,omitempty"`

	HTMLResources     []HTMLResource   `xml:"HTMLResource,omitempty"`
	IFrameResources   []string         `xml:"IFrameResource,omitempty"`
	StaticResources   []StaticResource `xml:"StaticResource,omitempty"`
	IconClicks        *IconClicks      `xml:",omitempty"`
	IconViewTrackings []CDATAString    `xml:"IconViewTracking,omitempty"`
}

// IconClicks holds the click-through and click trackers of an icon.
type IconClicks struct {
	// VAST 4.1: images shown where the click-through can't be opened (e.g. CTV).
	IconClickFallbackImages []IconClickFallbackImage `xml:"IconClickFallbackImages>IconClickFallbackImage,omitempty"`
	IconClickThrough        *CDATAString             `xml:",omitempty"`
	IconClickTrackings      []IconClickTracking      `xml:"IconClickTracking,omitempty"`
}

// IconClickFallbackImage is an image shown instead of the icon's click-through page.
type IconClickFallbackImage struct {
	Height         int          `xml:"height,attr,omitempty"`
	Width          int          `xml:"width,attr,omitempty"`
	AltText        string       `xml:",omitempty"`
	StaticResource *CDATAString `xml:",omitempty"`
}

// IconClickTracking is a URL to ping when the icon is clicked.
type IconClickTracking struct {
	ID  string `xml:"id,attr,omitempty"`
	URI string `xml:",cdata"`
}

// Tracking defines an event tracking URL
type Tracking struct {
	// The name of the event to track for the element. The creativeView should
	// always be requested when present.
	//
	// Possible values are creativeView, start, firstQuartile, midpoint, thirdQuartile,
	// complete, mute, unmute, pause, rewind, resume, fullscreen, exitFullscreen, expand,
	// collapse, acceptInvitation, close, skip, progress.
	Event string `xml:"event,attr"`
	// The time during the video at which this url should be pinged. Must be present for
	// progress event. Must match (\d{2}:[0-5]\d:[0-5]\d(\.\d\d\d)?|1?\d?\d(\.?\d)*%)
	Offset *Offset `xml:"offset,attr,omitempty"`
	URI    string  `xml:",cdata"`
}

// StaticResource is the URL to a static file, such as an image or SWF file
type StaticResource struct {
	// Mime type of static resource
	CreativeType string `xml:"creativeType,attr,omitempty"`
	// URL to a static file, such as an image or SWF file
	URI string `xml:",cdata"`
}

// HTMLResource is a container for HTML data
type HTMLResource struct {
	// Specifies whether the HTML is XML-encoded
	XMLEncoded bool   `xml:"xmlEncoded,attr,omitempty"`
	HTML       []byte `xml:",cdata"`
}

// AdParameters defines arbitrary ad parameters
type AdParameters struct {
	// Specifies whether the parameters are XML-encoded
	XMLEncoded bool   `xml:"xmlEncoded,attr,omitempty"`
	Parameters []byte `xml:",cdata"`
}

// VideoClicks contains types of video clicks
type VideoClicks struct {
	ClickThroughs  []VideoClick `xml:"ClickThrough,omitempty"`
	ClickTrackings []VideoClick `xml:"ClickTracking,omitempty"`
	CustomClicks   []VideoClick `xml:"CustomClick,omitempty"`
}

// VideoClick defines a click URL for a linear creative
type VideoClick struct {
	ID  string `xml:"id,attr,omitempty"`
	URI string `xml:",cdata"`
}

// MediaFile defines a reference to a linear creative asset
type MediaFile struct {
	// Optional identifier
	ID string `xml:"id,attr,omitempty"`
	// Method of delivery of ad (either "streaming" or "progressive")
	Delivery string `xml:"delivery,attr"`
	// MIME type. Popular MIME types include, but are not limited to
	// “video/x-ms-wmv” for Windows Media, and “video/x-flv” for Flash
	// Video. Image ads or interactive ads can be included in the
	// MediaFiles section with appropriate Mime types
	Type string `xml:"type,attr"`
	// The codec used to produce the media file.
	Codec string `xml:"codec,attr,omitempty"`
	// Bitrate of encoded video in Kbps. If bitrate is supplied, MinBitrate
	// and MaxBitrate should not be supplied.
	Bitrate int `xml:"bitrate,attr,omitempty"`
	// Minimum bitrate of an adaptive stream in Kbps. If MinBitrate is supplied,
	// MaxBitrate must be supplied and Bitrate should not be supplied.
	MinBitrate int `xml:"minBitrate,attr,omitempty"`
	// Maximum bitrate of an adaptive stream in Kbps. If MaxBitrate is supplied,
	// MinBitrate must be supplied and Bitrate should not be supplied.
	MaxBitrate int `xml:"maxBitrate,attr,omitempty"`
	// Pixel dimensions of video.
	Width int `xml:"width,attr"`
	// Pixel dimensions of video.
	Height int `xml:"height,attr"`
	// Whether it is acceptable to scale the image.
	Scalable bool `xml:"scalable,attr,omitempty"`
	// Whether the ad must have its aspect ratio maintained when scales.
	MaintainAspectRatio bool `xml:"maintainAspectRatio,attr,omitempty"`
	// The APIFramework defines the method to use for communication if the MediaFile
	// is interactive. Suggested values for this element are “VPAID”, “FlashVars”
	// (for Flash/Flex), “initParams” (for Silverlight) and “GetVariables” (variables
	// placed in key/value pairs on the asset request).
	APIFramework string `xml:"apiFramework,attr,omitempty"`
	// VAST 4 attributes, kept verbatim.
	FileSize  string `xml:"fileSize,attr,omitempty"`
	MediaType string `xml:"mediaType,attr,omitempty"`
	URI       string `xml:",cdata"`
}

// Mezzanine is the VAST 4 high quality source file used for transcoding (SSAI).
type Mezzanine struct {
	ID        string `xml:"id,attr,omitempty"`
	Delivery  string `xml:"delivery,attr,omitempty"`
	Type      string `xml:"type,attr,omitempty"`
	Width     string `xml:"width,attr,omitempty"`
	Height    string `xml:"height,attr,omitempty"`
	Codec     string `xml:"codec,attr,omitempty"`
	FileSize  string `xml:"fileSize,attr,omitempty"`
	MediaType string `xml:"mediaType,attr,omitempty"`
	URI       string `xml:",cdata"`
}

// InteractiveCreativeFile is the VAST 4 interactive (e.g. SIMID) file for a linear creative.
type InteractiveCreativeFile struct {
	Type             string `xml:"type,attr,omitempty"`
	APIFramework     string `xml:"apiFramework,attr,omitempty"`
	VariableDuration string `xml:"variableDuration,attr,omitempty"`
	URI              string `xml:",cdata"`
}

// ClosedCaptionFiles is the VAST 4.1 container of caption files.
type ClosedCaptionFiles struct {
	Files []ClosedCaptionFile `xml:"ClosedCaptionFile,omitempty"`
}

// ClosedCaptionFile is a caption file for a linear creative.
type ClosedCaptionFile struct {
	Type     string `xml:"type,attr,omitempty"`
	Language string `xml:"language,attr,omitempty"`
	URI      string `xml:",cdata"`
}

// UniversalAdID identifies a creative across systems (required in VAST 4).
type UniversalAdID struct {
	IDRegistry string `xml:"idRegistry,attr,omitempty"`
	// VAST 4.0 only; 4.1 moved the value into the element.
	IDValue string `xml:"idValue,attr,omitempty"`
	Value   string `xml:",chardata"`
}

// Category is a VAST 4 ad category, used by InLine Category and Wrapper BlockedAdCategories.
type Category struct {
	Authority string `xml:"authority,attr,omitempty"`
	Value     string `xml:",chardata"`
}

// ViewableImpression holds the VAST 4 viewability trackers.
type ViewableImpression struct {
	ID               string        `xml:"id,attr,omitempty"`
	Viewable         []CDATAString `xml:"Viewable,omitempty"`
	NotViewable      []CDATAString `xml:"NotViewable,omitempty"`
	ViewUndetermined []CDATAString `xml:"ViewUndetermined,omitempty"`
}

// Extensions defines extensions
type Extensions struct {
	Extensions []Extension `xml:"Extension,omitempty"`
}

// CreativeExtensions defines extensions for creatives
type CreativeExtensions struct {
	Extensions []Extension `xml:"CreativeExtension,omitempty"`
}

// Extension represent aribtrary XML provided by the platform to extend the VAST response
type Extension struct {
	Type string `xml:"type,attr,omitempty"`
	Data []byte `xml:",innerxml"`
}

type CompanionClickThrough struct {
	// URL to a static file, such as an image or SWF file
	URI string `xml:",cdata"`
}

type CompanionClickTracking struct {
	ID  string `xml:"id,attr,omitempty"`
	URI string `xml:",cdata"`
}

// NonLinearClickTracking is a URL to ping when the non-linear ad is clicked.
type NonLinearClickTracking struct {
	ID  string `xml:"id,attr,omitempty"`
	URI string `xml:",cdata"`
}

// Survey is the URL of a survey vendor request.
type Survey struct {
	// MIME type of the resource being served
	Type string `xml:"type,attr,omitempty"`
	URI  string `xml:",cdata"`
}

// The <AdVerifications> element contains one or more <Verification> elements, which list the resources and metadata
// required to execute third-party measurement code in order to verify creative playback.
type AdVerifications struct {
	AdVerifications []Verification `xml:"Verification,omitempty"`
}

// The <Verification> element contains the executable and bootstrapping data required to run the measurement code for
// a single verification vendor.
type Verification struct {
	Vendor string `xml:"vendor,attr"`
	// VAST 4.1 allows several, e.g. a browser and an in-app script.
	JavaScriptResources    []JavaScriptResource    `xml:"JavaScriptResource,omitempty"`
	ExecutableResources    []ExecutableResource    `xml:"ExecutableResource,omitempty"`
	TrackingEvents         []Tracking              `xml:"TrackingEvents>Tracking,omitempty"`
	VerificationParameters *VerificationParameters `xml:",omitempty"`
}

// JavaScriptResource is a container for the URI to the JavaScript file used to collect verification data.
type JavaScriptResource struct {
	// The name of the API framework used to execute the AdVerification code (required)
	APIFramework string `xml:"apiFramework,attr"`
	// If "true", this resource is optimized and able to execute in an environment without DOM and other browser
	// built-ins (required)
	BrowserOptional bool `xml:"browserOptional,attr"`
	// URL to the JavaScript used to collect data
	URI string `xml:",cdata"`
}

// ExecutableResource is a reference to a non-JavaScript or custom-integration resource intended for collecting
// verification data via the listed apiFramework.
type ExecutableResource struct {
	// The name of the API framework used to execute the AdVerification code (required)
	APIFramework string `xml:"apiFramework,attr"`
	// The type of executable resource provided
	Type string `xml:"type,attr,omitempty"`
	// A CDATA-wrapped reference to the resource
	URI string `xml:",cdata"`
}

// VerificationParameters contains a CDATA-wrapped string intended for bootstrapping the verification code and providing
// metadata about the current impression.
type VerificationParameters struct {
	// CDATA-wrapped metadata string for the verification executable
	URI string `xml:",cdata"`
}

func (v *VAST) GetDuration() (string, error) {
	ads := v.Ads
	if len(ads) == 0 {
		return "", errors.New("no Ads in Vast")
	}
	inline := ads[0].InLine
	if inline == nil {
		return "", errors.New("no Inline in Vast")
	}
	creatives := inline.Creatives
	if len(creatives) == 0 {
		return "", errors.New("no Creatives in Vast")
	}
	linear := creatives[0].Linear
	if linear == nil {
		return "", errors.New("no Linear object in first creative")
	}
	return linear.Duration, nil
}

func formatVastString(url string) string {
	return strings.TrimSpace(url)
}

func (v *VAST) SetMediaFileDefaultSize(mediaFileDefaultHeight, mediaFileDefaultWidth int) {
	v.mediaFileDefaultHeight = mediaFileDefaultHeight
	v.mediaFileDefaultWidth = mediaFileDefaultWidth
}

func (mf *MediaFile) fixMediaFileAttrs(mediaFileDefaultHeight, mediaFileDefaultWidth int) {
	if mf.Height == 0 || mf.Width == 0 {
		mf.Height = mediaFileDefaultHeight
		mf.Width = mediaFileDefaultWidth
	}
}

func (v *VAST) formatVastStrings() {
	if len(v.Ads) == 0 {
		return
	}

	for _, ad := range v.Ads {
		if ad.InLine == nil {
			return
		}
		inline := ad.InLine
		if inline.AdSystem != nil {
			ad.InLine.AdSystem.Name = formatVastString(inline.AdSystem.Name)
		}
		if inline.AdTitle != nil {
			inline.AdTitle.Name = formatVastString(inline.AdTitle.Name)
		}
		for i := range inline.Impressions {
			imp := &inline.Impressions[i]
			imp.URI = formatVastString(imp.URI)
		}
		for _, creative := range ad.InLine.Creatives {
			if creative.Linear != nil {
				linear := creative.Linear
				for i := range linear.TrackingEvents {
					track := &linear.TrackingEvents[i]
					track.URI = formatVastString(track.URI)
				}
				if linear.VideoClicks != nil {
					for i := range linear.VideoClicks.ClickThroughs {
						click := &linear.VideoClicks.ClickThroughs[i]
						click.URI = formatVastString(click.URI)
					}
					for i := range linear.VideoClicks.ClickTrackings {
						click := &linear.VideoClicks.ClickTrackings[i]
						click.URI = formatVastString(click.URI)
					}

					for i := range linear.VideoClicks.ClickTrackings {
						click := &linear.VideoClicks.ClickTrackings[i]
						click.URI = formatVastString(click.URI)
					}
				}
				for i := range linear.MediaFiles {
					media := &linear.MediaFiles[i]
					media.fixMediaFileAttrs(v.mediaFileDefaultHeight, v.mediaFileDefaultWidth)
					media.URI = formatVastString(media.URI)
				}
			}
			if creative.NonLinearAds != nil {
				nonLinears := creative.NonLinearAds
				for i := range nonLinears.TrackingEvents {
					track := &nonLinears.TrackingEvents[i]
					track.URI = formatVastString(track.URI)
				}
			}
		}
		for i := range inline.Error {
			err := &inline.Error[i]
			err.URI = formatVastString(err.URI)
		}
	}
}
