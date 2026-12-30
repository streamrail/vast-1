package vast

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// loadFixture parses with FromXML, so the structural tests below cover the parser callers use.
func loadFixture(path string) (*VAST, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return FromXML(b)
}

func TestInlineLinear(t *testing.T) {
	v, err := loadFixture("testdata/vast_inline_linear.xml")
	if !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, "2.0", v.Version)
	if assert.Len(t, v.Ads, 1) {
		ad := v.Ads[0]
		assert.Equal(t, "601364", ad.ID)
		assert.Nil(t, ad.Wrapper)
		assert.Equal(t, 0, ad.Sequence)
		if assert.NotNil(t, ad.InLine) {
			inline := ad.InLine
			assert.Equal(t, "Acudeo Compatible", inline.AdSystem.Name)
			assert.Equal(t, "1.0", inline.AdSystem.Version)
			assert.Equal(t, "VAST 2.0 Instream Test 1", inline.AdTitle.Name)
			assert.Equal(t, "VAST 2.0 Instream Test 1", inline.Description)
			if assert.Len(t, inline.Error, 2) {
				assert.Equal(t, "http://myErrorURL/error", inline.Error[0].URI)
				assert.Equal(t, "http://myErrorURL/error2", inline.Error[1].URI)
			}
			if assert.Len(t, inline.Impressions, 2) {
				assert.Equal(t, "http://myTrackingURL/impression", inline.Impressions[0].URI)
				assert.Equal(t, "http://myTrackingURL/impression2", inline.Impressions[1].URI)
				assert.Equal(t, "foo", inline.Impressions[1].ID)
			}
			if assert.Len(t, inline.Creatives, 2) {
				crea1 := inline.Creatives[0]
				assert.Equal(t, "601364", crea1.AdID)
				assert.Nil(t, crea1.NonLinearAds)
				assert.Nil(t, crea1.CompanionAds)
				if assert.NotNil(t, crea1.Linear) {
					linear := crea1.Linear
					assert.Equal(t, "00:00:30", linear.Duration)
					if assert.Len(t, linear.TrackingEvents, 6) {
						assert.Equal(t, linear.TrackingEvents[0].Event, "creativeView")
						assert.Equal(t, linear.TrackingEvents[0].URI, "http://myTrackingURL/creativeView")
						assert.Equal(t, linear.TrackingEvents[1].Event, "start")
						assert.Equal(t, linear.TrackingEvents[1].URI, "http://myTrackingURL/start")
					}
					if assert.NotNil(t, linear.VideoClicks) {
						if assert.Len(t, linear.VideoClicks.ClickThroughs, 1) {
							assert.Equal(t, linear.VideoClicks.ClickThroughs[0].URI, "http://www.tremormedia.com")
						}
						if assert.Len(t, linear.VideoClicks.ClickTrackings, 1) {
							assert.Equal(t, linear.VideoClicks.ClickTrackings[0].URI, "http://myTrackingURL/click")
						}
						assert.Len(t, linear.VideoClicks.CustomClicks, 0)
					}
					if assert.Len(t, linear.MediaFiles, 1) {
						mf := linear.MediaFiles[0]
						assert.Equal(t, "progressive", mf.Delivery)
						assert.Equal(t, "video/x-flv", mf.Type)
						assert.Equal(t, 500, mf.Bitrate)
						assert.Equal(t, 400, mf.Width)
						assert.Equal(t, 300, mf.Height)
						assert.Equal(t, true, mf.Scalable)
						assert.Equal(t, true, mf.MaintainAspectRatio)
						assert.Equal(t, "http://cdnp.tremormedia.com/video/acudeo/Carrot_400x300_500kb.flv", mf.URI)
					}
				}

				crea2 := inline.Creatives[1]
				assert.Equal(t, "601364-Companion", crea2.AdID)
				assert.Nil(t, crea2.NonLinearAds)
				assert.Nil(t, crea2.Linear)
				if assert.NotNil(t, crea2.CompanionAds) {
					assert.Equal(t, "all", crea2.CompanionAds.Required)
					if assert.Len(t, crea2.CompanionAds.Companions, 2) {
						comp1 := crea2.CompanionAds.Companions[0]
						assert.Equal(t, 300, comp1.Width)
						assert.Equal(t, 250, comp1.Height)
						if assert.Len(t, comp1.StaticResources, 1) {
							assert.Equal(t, "image/jpeg", comp1.StaticResources[0].CreativeType)
							assert.Equal(t, "http://demo.tremormedia.com/proddev/vast/Blistex1.jpg", comp1.StaticResources[0].URI)
						}
						if assert.Len(t, comp1.TrackingEvents, 1) {
							assert.Equal(t, "creativeView", comp1.TrackingEvents[0].Event)
							assert.Equal(t, "http://myTrackingURL/firstCompanionCreativeView", comp1.TrackingEvents[0].URI)
						}
						assert.Equal(t, "http://www.tremormedia.com", comp1.CompanionClickThrough.URI)

						comp2 := crea2.CompanionAds.Companions[1]
						assert.Equal(t, 728, comp2.Width)
						assert.Equal(t, 90, comp2.Height)
						if assert.Len(t, comp2.StaticResources, 1) {
							assert.Equal(t, "image/jpeg", comp2.StaticResources[0].CreativeType)
							assert.Equal(t, "http://demo.tremormedia.com/proddev/vast/728x90_banner1.jpg", comp2.StaticResources[0].URI)
						}
						assert.Equal(t, "http://www.tremormedia.com", comp2.CompanionClickThrough.URI)
					}
				}
			}
		}
	}
}

func TestInlineNonLinear(t *testing.T) {
	v, err := loadFixture("testdata/vast_inline_nonlinear.xml")
	if !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, "2.0", v.Version)
	if assert.Len(t, v.Ads, 1) {
		ad := v.Ads[0]
		assert.Equal(t, "602678", ad.ID)
		assert.Nil(t, ad.Wrapper)
		assert.Equal(t, 0, ad.Sequence)
		if assert.NotNil(t, ad.InLine) {
			inline := ad.InLine
			assert.Equal(t, "Acudeo Compatible", inline.AdSystem.Name)
			assert.Equal(t, "NonLinear Test Campaign 1", inline.AdTitle.Name)
			assert.Equal(t, "NonLinear Test Campaign 1", inline.Description)
			assert.Equal(t, &Survey{URI: "http://mySurveyURL/survey"}, inline.Survey)
			if assert.Len(t, inline.Error, 1) {
				assert.Equal(t, "http://myErrorURL/error", inline.Error[0].URI)
			}
			if assert.Len(t, inline.Impressions, 1) {
				assert.Equal(t, "http://myTrackingURL/impression", inline.Impressions[0].URI)
			}
			if assert.Len(t, inline.Creatives, 2) {
				crea1 := inline.Creatives[0]
				assert.Equal(t, "602678-NonLinear", crea1.AdID)
				assert.Nil(t, crea1.Linear)
				assert.Nil(t, crea1.CompanionAds)
				if assert.NotNil(t, crea1.NonLinearAds) {
					nonlin := crea1.NonLinearAds
					if assert.Len(t, nonlin.TrackingEvents, 5) {
						assert.Equal(t, nonlin.TrackingEvents[0].Event, "creativeView")
						assert.Equal(t, nonlin.TrackingEvents[0].URI, "http://myTrackingURL/nonlinear/creativeView")
						assert.Equal(t, nonlin.TrackingEvents[1].Event, "expand")
						assert.Equal(t, nonlin.TrackingEvents[1].URI, "http://myTrackingURL/nonlinear/expand")
					}
					if assert.Len(t, nonlin.NonLinears, 2) {
						assert.Equal(t, "image/jpeg", nonlin.NonLinears[0].StaticResources[0].CreativeType)
						assert.Equal(t, "http://demo.tremormedia.com/proddev/vast/50x300_static.jpg", strings.TrimSpace(nonlin.NonLinears[0].StaticResources[0].URI))
						assert.Equal(t, "image/jpeg", nonlin.NonLinears[1].StaticResources[0].CreativeType)
						assert.Equal(t, "http://demo.tremormedia.com/proddev/vast/50x450_static.jpg", strings.TrimSpace(nonlin.NonLinears[1].StaticResources[0].URI))
						assert.Equal(t, "http://www.tremormedia.com", strings.TrimSpace(nonlin.NonLinears[1].NonLinearClickThrough))
					}
				}

				crea2 := inline.Creatives[1]
				assert.Equal(t, "602678-Companion", crea2.AdID)
				assert.Nil(t, crea2.NonLinearAds)
				assert.Nil(t, crea2.Linear)
				if assert.NotNil(t, crea2.CompanionAds) {
					if assert.Len(t, crea2.CompanionAds.Companions, 2) {
						comp1 := crea2.CompanionAds.Companions[0]
						assert.Equal(t, 300, comp1.Width)
						assert.Equal(t, 250, comp1.Height)
						if assert.Len(t, comp1.StaticResources, 1) {
							assert.Equal(t, "application/x-shockwave-flash", comp1.StaticResources[0].CreativeType)
							assert.Equal(t, "http://demo.tremormedia.com/proddev/vast/300x250_companion_1.swf", comp1.StaticResources[0].URI)
						}
						assert.Equal(t, "http://www.tremormedia.com", comp1.CompanionClickThrough.URI)

						comp2 := crea2.CompanionAds.Companions[1]
						assert.Equal(t, 728, comp2.Width)
						assert.Equal(t, 90, comp2.Height)
						if assert.Len(t, comp2.StaticResources, 1) {
							assert.Equal(t, "image/jpeg", comp2.StaticResources[0].CreativeType)
							assert.Equal(t, "http://demo.tremormedia.com/proddev/vast/728x90_banner1.jpg", comp2.StaticResources[0].URI)
						}
						if assert.Len(t, comp2.TrackingEvents, 1) {
							assert.Equal(t, "creativeView", comp2.TrackingEvents[0].Event)
							assert.Equal(t, "http://myTrackingURL/secondCompanion", comp2.TrackingEvents[0].URI)
						}
						assert.Equal(t, "http://www.tremormedia.com", comp2.CompanionClickThrough.URI)
					}
				}
			}
		}
	}
}

func TestWrapperLinear(t *testing.T) {
	v, err := loadFixture("testdata/vast_wrapper_linear_1.xml")
	if !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, "2.0", v.Version)
	if assert.Len(t, v.Ads, 1) {
		ad := v.Ads[0]
		assert.Equal(t, "602833", ad.ID)
		assert.Equal(t, 0, ad.Sequence)
		assert.Nil(t, ad.InLine)
		if assert.NotNil(t, ad.Wrapper) {
			wrapper := ad.Wrapper
			assert.Equal(t, "http://demo.tremormedia.com/proddev/vast/vast_inline_linear.xml", wrapper.VASTAdTagURI.CDATA)
			assert.Equal(t, "Acudeo Compatible", wrapper.AdSystem.Name)
			if assert.Len(t, wrapper.Error, 1) {
				assert.Equal(t, "http://myErrorURL/wrapper/error", wrapper.Error[0].URI)
			}
			if assert.Len(t, wrapper.Impressions, 1) {
				assert.Equal(t, "http://myTrackingURL/wrapper/impression", wrapper.Impressions[0].URI)
			}

			if assert.Len(t, wrapper.Creatives, 3) {
				crea1 := wrapper.Creatives[0]
				assert.Equal(t, "602833", crea1.AdID)
				assert.Nil(t, crea1.NonLinearAds)
				assert.Nil(t, crea1.CompanionAds)
				if assert.NotNil(t, crea1.Linear) {
					linear := crea1.Linear
					if assert.Len(t, linear.TrackingEvents, 11) {
						assert.Equal(t, linear.TrackingEvents[0].Event, "creativeView")
						assert.Equal(t, linear.TrackingEvents[0].URI, "http://myTrackingURL/wrapper/creativeView")
						assert.Equal(t, linear.TrackingEvents[1].Event, "start")
						assert.Equal(t, linear.TrackingEvents[1].URI, "http://myTrackingURL/wrapper/start")
					}
					assert.Nil(t, linear.VideoClicks)
				}

				crea2 := wrapper.Creatives[1]
				assert.Equal(t, "", crea2.AdID)
				assert.Nil(t, crea2.CompanionAds)
				assert.Nil(t, crea2.NonLinearAds)
				if assert.NotNil(t, crea2.Linear) {
					if assert.Len(t, crea2.Linear.VideoClicks.ClickTrackings, 1) {
						assert.Equal(t, "http://myTrackingURL/wrapper/click", crea2.Linear.VideoClicks.ClickTrackings[0].URI)
					}
				}

				crea3 := wrapper.Creatives[2]
				assert.Equal(t, "602833-NonLinearTracking", crea3.AdID)
				assert.Nil(t, crea3.CompanionAds)
				assert.Nil(t, crea3.Linear)
				if assert.NotNil(t, crea3.NonLinearAds) {
					if assert.Len(t, crea3.NonLinearAds.TrackingEvents, 1) {
						assert.Equal(t, "creativeView", crea3.NonLinearAds.TrackingEvents[0].Event)
						assert.Equal(t, "http://myTrackingURL/wrapper/creativeView", crea3.NonLinearAds.TrackingEvents[0].URI)
					}
				}
			}
		}
	}
}

func TestWrapperNonLinear(t *testing.T) {
	v, err := loadFixture("testdata/vast_wrapper_nonlinear_1.xml")
	if !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, "2.0", v.Version)
	if assert.Len(t, v.Ads, 1) {
		ad := v.Ads[0]
		assert.Equal(t, "602867", ad.ID)
		assert.Equal(t, 0, ad.Sequence)
		assert.Nil(t, ad.InLine)
		if assert.NotNil(t, ad.Wrapper) {
			wrapper := ad.Wrapper
			assert.Equal(t, "http://demo.tremormedia.com/proddev/vast/vast_inline_nonlinear2.xml", wrapper.VASTAdTagURI.CDATA)
			assert.Equal(t, "Acudeo Compatible", wrapper.AdSystem.Name)
			if assert.Len(t, wrapper.Error, 1) {
				assert.Equal(t, "http://myErrorURL/wrapper/error", wrapper.Error[0].URI)
			}
			if assert.Len(t, wrapper.Impressions, 1) {
				assert.Equal(t, "http://myTrackingURL/wrapper/impression", wrapper.Impressions[0].URI)
			}

			if assert.Len(t, wrapper.Creatives, 2) {
				crea1 := wrapper.Creatives[0]
				assert.Equal(t, "602867", crea1.AdID)
				assert.Nil(t, crea1.NonLinearAds)
				assert.Nil(t, crea1.CompanionAds)
				assert.NotNil(t, crea1.Linear)

				crea2 := wrapper.Creatives[1]
				assert.Equal(t, "602867-NonLinearTracking", crea2.AdID)
				assert.Nil(t, crea2.CompanionAds)
				assert.Nil(t, crea2.Linear)
				if assert.NotNil(t, crea2.NonLinearAds) {
					if assert.Len(t, crea2.NonLinearAds.TrackingEvents, 5) {
						assert.Equal(t, "creativeView", crea2.NonLinearAds.TrackingEvents[0].Event)
						assert.Equal(t, "http://myTrackingURL/wrapper/nonlinear/creativeView/creativeView", crea2.NonLinearAds.TrackingEvents[0].URI)
					}
				}
			}
		}
	}
}

// TestWrapperVAST3 covers a VAST 3 wrapper laid out the way DSPs send it: indented, with the
// tag URI on its own lines inside CDATA and a multi-line script in an extension.
func TestWrapperVAST3(t *testing.T) {
	v, err := loadFixture("testdata/vast3_wrapper.xml")
	require.NoError(t, err)

	assert.Equal(t, "3.0", v.Version)
	require.Len(t, v.Ads, 1)

	ad := v.Ads[0]
	assert.Equal(t, "w3-1", ad.ID)
	assert.Equal(t, 1, ad.Sequence)
	assert.Nil(t, ad.InLine)
	require.NotNil(t, ad.Wrapper)

	w := ad.Wrapper
	assert.Equal(t, &AdSystem{Version: "3.0", Name: "DSP Wrapper"}, w.AdSystem)
	assert.Equal(t, "https://dsp.example/vast3?cb=123&w=640&h=360", w.VASTAdTagURI.CDATA, "CDATA edges trimmed")
	assert.Equal(t, []Error{{URI: "https://dsp.example/error?code=[ERRORCODE]"}}, w.Error)
	assert.Equal(t, []Impression{
		{ID: "dsp", URI: "https://dsp.example/imp?p=${AUCTION_PRICE}"},
		{URI: "https://measure.example/imp"},
	}, w.Impressions)

	require.Len(t, w.Creatives, 2)

	linearCreative := w.Creatives[0]
	assert.Equal(t, "c-1", linearCreative.ID)
	assert.Equal(t, "ad-1", linearCreative.AdID)
	require.NotNil(t, linearCreative.Linear)

	tracking := linearCreative.Linear.TrackingEvents
	require.Len(t, tracking, 5)
	assert.Equal(t, Tracking{Event: "start", URI: "https://dsp.example/start"}, tracking[0])
	assert.Equal(t, "progress", tracking[2].Event)
	require.NotNil(t, tracking[2].Offset)
	require.NotNil(t, tracking[2].Offset.Duration)
	assert.Equal(t, Duration(5*time.Second), *tracking[2].Offset.Duration)
	require.NotNil(t, tracking[3].Offset)
	assert.InDelta(t, 0.25, tracking[3].Offset.Percent, 0.0001)
	require.NotNil(t, linearCreative.Linear.VideoClicks)
	assert.Equal(t, []VideoClick{{ID: "ct", URI: "https://dsp.example/click"}}, linearCreative.Linear.VideoClicks.ClickTrackings)

	companionCreative := w.Creatives[1]
	require.NotNil(t, companionCreative.CompanionAds)
	assert.Equal(t, "any", companionCreative.CompanionAds.Required)
	require.Len(t, companionCreative.CompanionAds.Companions, 1)

	companion := companionCreative.CompanionAds.Companions[0]
	assert.Equal(t, 300, companion.Width)
	assert.Equal(t, 250, companion.Height)
	assert.Equal(t, []Tracking{{Event: "creativeView", URI: "https://dsp.example/comp-view"}}, companion.TrackingEvents)

	require.NotNil(t, w.Extensions)
	require.Len(t, w.Extensions.Extensions, 1)
	assert.Equal(t, "dsp-script", w.Extensions.Extensions[0].Type)
	assert.Contains(t, string(w.Extensions.Extensions[0].Data), "var a = 1;\nvar b = 2;", "newlines inside the script kept")
}

func TestVAST_GetVastType_Fixtures(t *testing.T) {
	tests := []struct {
		fixture string
		want    string
		wantErr bool
	}{
		{fixture: "vast_inline_linear.xml", want: VastCreativeType},
		{fixture: "liverail-vast2-linear-companion.xml", want: VastCreativeType},
		{fixture: "vast4_inline_full.xml", want: VastCreativeType},
		{fixture: "vast4_icons_companions.xml", want: VastCreativeType},
		{fixture: "vast3_vpaid_pricing_text.xml", want: VpaidCreativeType},
		{fixture: "vast_wrapper_linear_1.xml", want: WrapperCreativeType},
		{fixture: "vast_wrapper_linear_2.xml", want: WrapperCreativeType},
		{fixture: "vast_wrapper_nonlinear_1.xml", want: WrapperCreativeType},
		{fixture: "vast_wrapper_nonlinear_2.xml", want: WrapperCreativeType},
		{fixture: "vast3_wrapper.xml", want: WrapperCreativeType},
		{fixture: "vast4_wrapper_full.xml", want: WrapperCreativeType},
		{fixture: "vast_inline_nonlinear.xml", wantErr: true},
		{fixture: "liverail-vast2-nonlinear.xml", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			v, err := loadFixture("testdata/" + tt.fixture)
			require.NoError(t, err)

			got, err := v.GetVastType()
			if tt.wantErr {
				assert.Error(t, err, "first creative isn't linear")

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestVAST_GetVastType_VPAID covers that only the first media file decides the type.
func TestVAST_GetVastType_VPAID(t *testing.T) {
	const (
		mp4   = `<MediaFile delivery="progressive" type="video/mp4" width="1" height="1"><![CDATA[https://cdn/a.mp4]]></MediaFile>`
		vpaid = `<MediaFile delivery="progressive" type="application/javascript" apiFramework="VPAID" width="1" height="1"><![CDATA[https://cdn/v.js]]></MediaFile>`
		lower = `<MediaFile delivery="progressive" type="application/javascript" apiFramework="vpaid" width="1" height="1"><![CDATA[https://cdn/v.js]]></MediaFile>`
	)

	tests := []struct {
		name       string
		mediaFiles string
		want       string
	}{
		{name: "VPAID first — vpaid", mediaFiles: vpaid + mp4, want: VpaidCreativeType},
		{name: "MP4 first, VPAID second — vast", mediaFiles: mp4 + vpaid, want: VastCreativeType},
		{name: "lowercase apiFramework — vpaid", mediaFiles: lower, want: VpaidCreativeType},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := `<VAST version="3.0"><Ad><InLine><AdSystem>D</AdSystem><Creatives><Creative><Linear>` +
				`<Duration>00:00:10</Duration><MediaFiles>` + tt.mediaFiles + `</MediaFiles></Linear></Creative></Creatives></InLine></Ad></VAST>`

			v, err := FromXML([]byte(doc))
			require.NoError(t, err)

			got, err := v.GetVastType()
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestVAST_GetMediaFileAndDuration(t *testing.T) {
	tests := []struct {
		fixture      string
		wantType     string
		wantAPI      string
		wantURI      string
		wantDuration string
	}{
		{
			fixture: "vast_inline_linear.xml", wantType: "video/x-flv", wantDuration: "00:00:30",
			wantURI: "http://cdnp.tremormedia.com/video/acudeo/Carrot_400x300_500kb.flv",
		},
		{
			fixture: "liverail-vast2-linear-companion.xml", wantType: "video/x-flv", wantDuration: "00:00:11",
			wantURI: "http://cdn.liverail.com/adasset4/1331/229/331/lo.flv",
		},
		{
			fixture: "vast3_vpaid_pricing_text.xml", wantType: "application/javascript", wantAPI: "VPAID", wantDuration: "00:00:30",
			wantURI: "https://cdn.example/v.js",
		},
		{
			fixture: "vast4_inline_full.xml", wantType: "video/mp4", wantDuration: "00:00:15",
			wantURI: "https://cdn.example/a.mp4",
		},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			v, err := loadFixture("testdata/" + tt.fixture)
			require.NoError(t, err)

			mf, linearDuration := v.GetMediaFile()
			require.NotNil(t, mf)
			assert.Equal(t, tt.wantType, mf.Type)
			assert.Equal(t, tt.wantAPI, mf.APIFramework)
			assert.Equal(t, tt.wantURI, mf.URI, "CDATA edges trimmed")
			assert.Equal(t, tt.wantDuration, linearDuration)

			duration, err := v.GetDuration()
			require.NoError(t, err)
			assert.Equal(t, tt.wantDuration, duration)
		})
	}
}

func TestVAST_GetMediaFileAndDuration_Wrapper(t *testing.T) {
	for _, fixture := range []string{"vast_wrapper_linear_1.xml", "vast3_wrapper.xml"} {
		t.Run(fixture, func(t *testing.T) {
			v, err := loadFixture("testdata/" + fixture)
			require.NoError(t, err)

			mf, _ := v.GetMediaFile()
			assert.Nil(t, mf, "a wrapper has no media files")

			_, err = v.GetDuration()
			assert.Error(t, err)
		})
	}
}

func TestInlineIcons(t *testing.T) {
	v, err := loadFixture("testdata/vast4_icons_companions.xml")
	require.NoError(t, err)

	linear := v.Ads[0].InLine.Creatives[0].Linear
	require.NotNil(t, linear.Icons)
	require.Len(t, linear.Icons.Icons, 2)

	adChoices := linear.Icons.Icons[0]
	assert.Equal(t, "AdChoices", adChoices.Program)
	assert.Equal(t, 20, adChoices.Width)
	assert.Equal(t, "right", adChoices.XPosition)
	require.NotNil(t, adChoices.Offset)
	require.NotNil(t, adChoices.Offset.Duration)
	assert.Equal(t, Duration(time.Second), *adChoices.Offset.Duration)
	assert.Equal(t, []StaticResource{{CreativeType: "image/png", URI: "https://icons.example/adchoices.png"}}, adChoices.StaticResources)
	require.NotNil(t, adChoices.IconClicks)
	assert.Equal(t, &CDATAString{CDATA: "https://optout.example/?a=1&b=2"}, adChoices.IconClicks.IconClickThrough)
	assert.Equal(t, []IconClickTracking{{ID: "ict", URI: "https://dsp.example/icon-click"}}, adChoices.IconClicks.IconClickTrackings)
	require.Len(t, adChoices.IconClicks.IconClickFallbackImages, 1)
	assert.Equal(t, "Why this ad", adChoices.IconClicks.IconClickFallbackImages[0].AltText)
	assert.Equal(t, []CDATAString{{CDATA: "https://dsp.example/icon-view"}}, adChoices.IconViewTrackings)

	brand := linear.Icons.Icons[1]
	assert.Nil(t, brand.Offset)
	require.Len(t, brand.HTMLResources, 1)
	assert.Equal(t, "<div>brand</div>", string(brand.HTMLResources[0].HTML))
}

func TestCompanionAndNonLinearResources(t *testing.T) {
	v, err := loadFixture("testdata/vast4_icons_companions.xml")
	require.NoError(t, err)

	inline := v.Ads[0].InLine
	companion := inline.Creatives[1].CompanionAds.Companions[0]
	assert.Len(t, companion.StaticResources, 2)
	assert.Equal(t, []string{"https://cdn.example/c1.html"}, companion.IFrameResources)
	assert.Equal(t, "2", companion.PxRatio)
	assert.Equal(t, "end-card", companion.RenderingMode)
	assert.Equal(t, []*CompanionClickTracking{{ID: "cct-1", URI: "https://dsp.example/comp-click"}}, companion.CompanionClickTracking)

	nonLinear := inline.Creatives[2].NonLinearAds.NonLinears[0]
	assert.Len(t, nonLinear.StaticResources, 1)
	assert.Len(t, nonLinear.HTMLResources, 2)
	assert.Equal(t, []NonLinearClickTracking{{ID: "nlct", URI: "https://dsp.example/nl-click"}}, nonLinear.NonLinearClickTracking)

	assert.Equal(t, &Survey{Type: "text/javascript", URI: "https://survey.example/s.js"}, inline.Survey)

	wrapper := v.Ads[1].Wrapper
	assert.Equal(t, "SIMID", wrapper.Creatives[0].APIFramework)
	require.NotNil(t, wrapper.Creatives[0].Linear.SkipOffset)
	require.NotNil(t, wrapper.Creatives[0].Linear.Icons)
	assert.Len(t, wrapper.Creatives[0].Linear.Icons.Icons, 1)
	assert.Equal(t, []*CompanionClickTracking{{ID: "wcct", URI: "https://dsp.example/w-comp-click"}},
		wrapper.Creatives[1].CompanionAds.Companions[0].CompanionClickTracking)
	assert.Equal(t, []NonLinearClickTracking{{ID: "wnlct", URI: "https://dsp.example/w-nl-click"}},
		wrapper.Creatives[2].NonLinearAds.NonLinears[0].NonLinearClickTracking)
}
