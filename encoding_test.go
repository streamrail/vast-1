package vast

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readFixture(t testing.TB, name string) []byte {
	t.Helper()

	raw, err := os.ReadFile("testdata/" + name)
	require.NoError(t, err)

	return raw
}

func parseAndMarshal(t *testing.T, raw []byte) string {
	t.Helper()

	v, err := FromXML(raw)
	require.NoError(t, err)

	b, err := xml.Marshal(v)
	require.NoError(t, err)

	return string(b)
}

// TestFromXML_KeepsVAST4Content covers the elements the audit found missing from rebuilt VASTs.
func TestFromXML_KeepsVAST4Content(t *testing.T) {
	tests := []struct {
		name    string
		fixture string
		want    string
	}{
		{name: "Ad adType", fixture: "vast4_inline_full.xml", want: `adType="video"`},
		{name: "Ad conditionalAd", fixture: "vast4_inline_full.xml", want: `conditionalAd="false"`},
		{name: "AdServingId", fixture: "vast4_inline_full.xml", want: `<AdServingId>serving-1</AdServingId>`},
		{name: "Category", fixture: "vast4_inline_full.xml", want: `<Category authority="https://iabtechlab.com/categoryauthority">IAB1-1</Category>`},
		{name: "ViewableImpression", fixture: "vast4_inline_full.xml", want: `<ViewableImpression id="vi-1"><Viewable><![CDATA[https://dsp.example/viewable]]></Viewable>`},
		{name: "Pricing attributes", fixture: "vast4_inline_full.xml", want: `<Pricing model="cpm" currency="USD">1.25</Pricing>`},
		{name: "Expires", fixture: "vast4_inline_full.xml", want: `<Expires>3600</Expires>`},
		{name: "UniversalAdId", fixture: "vast4_inline_full.xml", want: `<UniversalAdId idRegistry="ad-id.org">UAI-123</UniversalAdId>`},
		{name: "Creative adId", fixture: "vast4_inline_full.xml", want: `adId="adid-1"`},
		{name: "MediaFile fileSize and mediaType", fixture: "vast4_inline_full.xml", want: `fileSize="1048576" mediaType="2D"`},
		{name: "Mezzanine", fixture: "vast4_inline_full.xml", want: `<Mezzanine id="mz-1" delivery="progressive" type="video/mp4" width="1920" height="1080"`},
		{name: "InteractiveCreativeFile", fixture: "vast4_inline_full.xml", want: `<InteractiveCreativeFile type="text/html" apiFramework="SIMID" variableDuration="true">`},
		{name: "ClosedCaptionFiles", fixture: "vast4_inline_full.xml", want: `<ClosedCaptionFile type="application/ttml+xml" language="fr">`},
		{name: "first of two JS resources", fixture: "vast4_inline_full.xml", want: `<JavaScriptResource apiFramework="omid" browserOptional="true"><![CDATA[https://v.example/web.js]]>`},
		{name: "AdParameters xmlEncoded as escaped text", fixture: "vast4_inline_full.xml", want: `<AdParameters xmlEncoded="true">&lt;p&gt;&#xA;&#x9;keep&lt;/p&gt;</AdParameters>`},
		{name: "newline in CDATA", fixture: "vast4_inline_full.xml", want: "var a = 1; // comment\nvar b = 2;"},
		{name: "newline and tab in VPAID AdParameters", fixture: "vast3_vpaid_pricing_text.xml", want: "\"a // b\nc\", \"tab\": \"x\ty\""},
		{name: "wrapper attributes", fixture: "vast4_wrapper_full.xml", want: `<Wrapper followAdditionalWrappers="false" allowMultipleAds="true" fallbackOnNoAd="1">`},
		{name: "wrapper Pricing", fixture: "vast4_wrapper_full.xml", want: `<Pricing model="cpm" currency="EUR">2.5</Pricing>`},
		{name: "wrapper ViewableImpression", fixture: "vast4_wrapper_full.xml", want: `<ViewableImpression><Viewable><![CDATA[https://dsp.example/wview]]></Viewable></ViewableImpression>`},
		{name: "BlockedAdCategories", fixture: "vast4_wrapper_full.xml", want: `<BlockedAdCategories authority="https://iabtechlab.com/categoryauthority">IAB26</BlockedAdCategories>`},
		{name: "wrapper UniversalAdId", fixture: "vast4_wrapper_full.xml", want: `<UniversalAdId idRegistry="clearcast.co.uk">CC-1</UniversalAdId>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := readFixture(t, tt.fixture)

			assert.Contains(t, parseAndMarshal(t, raw), tt.want)
		})
	}
}

// TestFromXML_KeepsIconsAndCompanions covers icons, repeated creative resources and click tracking IDs,
// inline and in a wrapper.
func TestFromXML_KeepsIconsAndCompanions(t *testing.T) {
	got := parseAndMarshal(t, readFixture(t, "vast4_icons_companions.xml"))

	for _, want := range []string{
		`<Icons><Icon program="AdChoices" width="20" height="20" xPosition="right" yPosition="top" offset="00:00:01" duration="00:00:14" pxratio="2">`,
		`<StaticResource creativeType="image/png"><![CDATA[https://icons.example/adchoices.png]]></StaticResource>`,
		`<IconClickFallbackImages><IconClickFallbackImage height="250" width="300"><AltText>Why this ad</AltText>` +
			`<StaticResource><![CDATA[https://icons.example/fallback.png]]></StaticResource></IconClickFallbackImage></IconClickFallbackImages>`,
		`<IconClickThrough><![CDATA[https://optout.example/?a=1&b=2]]></IconClickThrough>`,
		`<IconClickTracking id="ict"><![CDATA[https://dsp.example/icon-click]]></IconClickTracking>`,
		`<IconViewTracking><![CDATA[https://dsp.example/icon-view]]></IconViewTracking>`,
		`<Icon program="Brand" width="40" height="20" xPosition="left" yPosition="bottom"><HTMLResource><![CDATA[<div>brand</div>]]></HTMLResource></Icon>`,
		`pxratio="2" renderingMode="end-card"`,
		`<CompanionClickTracking id="cct-1"><![CDATA[https://dsp.example/comp-click]]></CompanionClickTracking>`,
		`<StaticResource creativeType="image/webp"><![CDATA[https://cdn.example/c1.webp]]></StaticResource>`,
		`<IFrameResource>https://cdn.example/c1.html</IFrameResource>`,
		`<HTMLResource><![CDATA[<div>overlay 2</div>]]></HTMLResource>`,
		`<NonLinearClickTracking id="nlct"><![CDATA[https://dsp.example/nl-click]]></NonLinearClickTracking>`,
		`<Survey type="text/javascript"><![CDATA[https://survey.example/s.js]]></Survey>`,
		`<Creative id="wlinear" apiFramework="SIMID">`,
		`<Linear skipoffset="00:00:05"><Icons><Icon program="AdChoices"`,
		`renderingMode="concurrent"`,
		`<CompanionClickTracking id="wcct"><![CDATA[https://dsp.example/w-comp-click]]></CompanionClickTracking>`,
		`<NonLinearClickTracking id="wnlct"><![CDATA[https://dsp.example/w-nl-click]]></NonLinearClickTracking>`,
	} {
		assert.Contains(t, got, want)
	}

	assert.NotContains(t, got, `<Icons program=`, "icon attributes belong on <Icon>, not <Icons>")
}

func TestFromXML_NoIcons_WritesNoIconsElement(t *testing.T) {
	got := parseAndMarshal(t, readFixture(t, "vast4_inline_full.xml"))

	assert.NotContains(t, got, "<Icons")
}

func TestFromXML_LayoutWhitespaceIsRemoved(t *testing.T) {
	got := parseAndMarshal(t, readFixture(t, "vast4_inline_full.xml"))

	assert.Contains(t, got, `<Impression id="dsp"><![CDATA[https://dsp.example/imp]]></Impression>`, "indentation around CDATA isn't part of the URL")
	assert.Contains(t, got, `<Description>Line one&#xA;line two</Description>`, "a newline inside text is kept")
}

// TestFromXML_RoundTripIsStable covers every fixture: VAST 2, 3 and 4, inline and wrapper, VPAID.
func TestFromXML_RoundTripIsStable(t *testing.T) {
	fixtures, err := filepath.Glob("testdata/*.xml")
	require.NoError(t, err)
	require.Len(t, fixtures, 13)

	for _, path := range fixtures {
		fixture := filepath.Base(path)
		t.Run(fixture, func(t *testing.T) {
			once := parseAndMarshal(t, readFixture(t, fixture))
			assert.Equal(t, once, parseAndMarshal(t, []byte(once)))
		})
	}
}

func TestFromXML_Malformed(t *testing.T) {
	_, err := FromXML([]byte(`<VAST version="4.0"><Ad>`))
	assert.Error(t, err)
}

func TestFromXML_KeepsEveryJavaScriptResource(t *testing.T) {
	v, err := FromXML(readFixture(t, "vast4_inline_full.xml"))
	require.NoError(t, err)

	resources := v.Ads[0].InLine.AdVerifications.AdVerifications[0].JavaScriptResources
	require.Len(t, resources, 2)
	assert.Equal(t, "https://v.example/web.js", resources[0].URI)
	assert.Equal(t, "https://v.example/app.js", resources[1].URI)
}

func TestAdParameters_MarshalXML(t *testing.T) {
	tests := []struct {
		name   string
		params AdParameters
		want   string
	}{
		{
			name:   "xmlEncoded — escaped text",
			params: AdParameters{XMLEncoded: true, Parameters: []byte("<p>")},
			want:   `<AdParameters xmlEncoded="true">&lt;p&gt;</AdParameters>`,
		},
		{
			name:   "xmlEncoded value sent already escaped inside CDATA — CDATA, not escaped twice",
			params: AdParameters{XMLEncoded: true, Parameters: []byte("&lt;p&gt;")},
			want:   `<AdParameters xmlEncoded="true"><![CDATA[&lt;p&gt;]]></AdParameters>`,
		},
		{
			name:   "not encoded — CDATA",
			params: AdParameters{Parameters: []byte(`<p>`)},
			want:   `<AdParameters><![CDATA[<p>]]></AdParameters>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := xml.Marshal(tt.params)
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(b))
		})
	}
}

func TestHTMLResource_MarshalXML(t *testing.T) {
	plain, err := xml.Marshal(HTMLResource{HTML: []byte("<b>")})
	require.NoError(t, err)
	assert.Equal(t, `<HTMLResource><![CDATA[<b>]]></HTMLResource>`, string(plain))

	encoded, err := xml.Marshal(HTMLResource{XMLEncoded: true, HTML: []byte("<b>")})
	require.NoError(t, err)
	assert.Equal(t, `<HTMLResource xmlEncoded="true">&lt;b&gt;</HTMLResource>`, string(encoded))

	escapedInCDATA, err := xml.Marshal(HTMLResource{XMLEncoded: true, HTML: []byte("&lt;b&gt;")})
	require.NoError(t, err)
	assert.Equal(t, `<HTMLResource xmlEncoded="true"><![CDATA[&lt;b&gt;]]></HTMLResource>`, string(escapedInCDATA))
}

// TestFromXML_XMLEncodedRoundTrip covers both ways an ad server sends XML-encoded content:
// each comes back in the form it was sent, so the player decodes it once to the same value.
func TestFromXML_XMLEncodedRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{name: "escaped text", in: `<AdParameters xmlEncoded="true">&lt;p&gt;x&lt;/p&gt;</AdParameters>`},
		{name: "escaped inside CDATA", in: `<AdParameters xmlEncoded="true"><![CDATA[&lt;p&gt;x&lt;/p&gt;]]></AdParameters>`},
		{name: "companion HTML, escaped text", in: `<HTMLResource xmlEncoded="true">&lt;b&gt;x&lt;/b&gt;</HTMLResource>`},
		{name: "companion HTML, escaped inside CDATA", in: `<HTMLResource xmlEncoded="true"><![CDATA[&lt;b&gt;x&lt;/b&gt;]]></HTMLResource>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var creative string
			if strings.HasPrefix(tt.in, "<AdParameters") {
				creative = `<Linear><Duration>00:00:10</Duration>` + tt.in + `</Linear>`
			} else {
				creative = `<CompanionAds><Companion width="1" height="1">` + tt.in + `</Companion></CompanionAds>`
			}

			doc := `<VAST version="4.1"><Ad><InLine><AdSystem>D</AdSystem><Creatives><Creative>` + creative +
				`</Creative></Creatives></InLine></Ad></VAST>`

			assert.Contains(t, parseAndMarshal(t, []byte(doc)), tt.in)
		})
	}
}

// TestFromXML_CDATAURLsAreTrimmed covers URLs a DSP puts on their own line inside CDATA:
// the whitespace around them must not reach the player.
func TestFromXML_CDATAURLsAreTrimmed(t *testing.T) {
	const doc = "<VAST version=\"4.1\"><Ad><Wrapper><AdSystem>D</AdSystem>" +
		"<Impression><![CDATA[\n  https://dsp/imp\n]]></Impression>" +
		"<VASTAdTagURI><![CDATA[\n\thttps://dsp/vast \n]]></VASTAdTagURI>" +
		"<Extensions><Extension><![CDATA[\nvar a = 1;\nvar b = 2;\n]]></Extension></Extensions>" +
		"</Wrapper></Ad></VAST>"

	got := parseAndMarshal(t, []byte(doc))

	assert.Contains(t, got, `<Impression><![CDATA[https://dsp/imp]]></Impression>`)
	assert.Contains(t, got, `<VASTAdTagURI><![CDATA[https://dsp/vast]]></VASTAdTagURI>`)
	assert.Contains(t, got, "var a = 1;\nvar b = 2;", "newlines inside a script are kept")
}

func TestVAST_MarshalXML(t *testing.T) {
	v, err := FromXML(readFixture(t, "vast3_vpaid_pricing_text.xml"))
	require.NoError(t, err)

	b, err := v.MarshalXML()
	require.NoError(t, err)

	assert.True(t, strings.HasPrefix(string(b), xml.Header+"<VAST"))
	assert.Contains(t, string(b), "a // b\nc", "newlines inside CDATA are kept")
}

func TestTrimLayout(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "indentation between tags", in: "<A>\n\t<B>x</B>\n</A>", want: "<A><B>x</B></A>"},
		{name: "whitespace around CDATA", in: "<A>\n  <![CDATA[u]]>\n</A>", want: "<A><![CDATA[u]]></A>"},
		{name: "CDATA edges trimmed, inner newline and tab kept", in: "<A><![CDATA[ a\n\tb ]]></A>", want: "<A><![CDATA[a\n\tb]]></A>"},
		{name: "CDATA URL on its own lines", in: "<A><![CDATA[\n  https://u\n]]></A>", want: "<A><![CDATA[https://u]]></A>"},
		{name: "whitespace-only CDATA", in: "<A><![CDATA[ \n ]]></A>", want: "<A><![CDATA[]]></A>"},
		{name: "empty CDATA", in: "<A><![CDATA[]]></A>", want: "<A><![CDATA[]]></A>"},
		{name: "text edges trimmed, inner newline kept", in: "<A>\n x\ny \n</A>", want: "<A>x\ny</A>"},
		{name: "text before CDATA keeps its trailing space", in: "<A>x <![CDATA[y]]></A>", want: "<A>x <![CDATA[y]]></A>"},
		{name: "text after CDATA keeps its leading space", in: "<A><![CDATA[y]]> x</A>", want: "<A><![CDATA[y]]> x</A>"},
		{name: "space between two CDATA sections kept", in: "<A><![CDATA[a]]> <![CDATA[b]]></A>", want: "<A><![CDATA[a]]> <![CDATA[b]]></A>"},
		{name: "attribute with > and newline untouched", in: "<A b=\"1>\n2\" c='>'>\n</A>", want: "<A b=\"1>\n2\" c='>'></A>"},
		{name: "comment and declaration untouched", in: "<?xml version=\"1.0\"?>\n<!-- a\n b -->\n<A/>", want: "<?xml version=\"1.0\"?><!-- a\n b --><A/>"},
		{name: "doctype with internal subset", in: "<!DOCTYPE A [<!ENTITY e \"x\">]>\n<A/>", want: "<!DOCTYPE A [<!ENTITY e \"x\">]><A/>"},
		{name: "unterminated CDATA copied to the end", in: "<A><![CDATA[x", want: "<A><![CDATA[x"},
		{name: "empty", in: "", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, string(trimLayout([]byte(tt.in))))
		})
	}
}

func BenchmarkFromXML(b *testing.B) {
	raw := readFixture(b, "vast4_inline_full.xml")

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		if _, err := FromXML(raw); err != nil {
			b.Fatal(err)
		}
	}
}

// TestFromXML_DurationAndOffsetWithNewlines covers attribute values that only parsed when FromXML
// stripped newlines and tabs from the whole document.
func TestFromXML_DurationAndOffsetWithNewlines(t *testing.T) {
	const doc = "<VAST version=\"3.0\"><Ad><InLine><AdSystem>D</AdSystem><Creatives><Creative>" +
		"<Linear skipoffset=\"\n00:00:05\t\"><Duration>00:00:10</Duration><TrackingEvents>" +
		"<Tracking event=\"progress\" offset=\"\t25%\n\"><![CDATA[https://t]]></Tracking></TrackingEvents></Linear></Creative>" +
		"<Creative><NonLinearAds><NonLinear width=\"1\" height=\"1\" minSuggestedDuration=\"00:00:\n03\"></NonLinear></NonLinearAds></Creative>" +
		"</Creatives></InLine></Ad></VAST>"

	got := parseAndMarshal(t, []byte(doc))

	assert.Contains(t, got, `skipoffset="00:00:05"`)
	assert.Contains(t, got, `offset="25%"`)
	assert.Contains(t, got, `minSuggestedDuration="00:00:03"`)
}
