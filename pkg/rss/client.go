package rss

import (
	"encoding/xml"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	httpClient *http.Client
	endpoint   *url.URL
}

//     <item>
//      <title>Christmas storm brings snow and rain and threatens US holiday travelers</title>
//      <link>https://www.theguardian.com/us-news/2026/dec/24/christmas-storm-us</link>
//      <description>&lt;p&gt;Tens of thousands of flights delayed amid heavy rain in north-east and blizzard-like conditions in midwest &lt;/p&gt;&lt;p&gt;Holiday travelers in the central and eastern US saw their plans snarled by a stormy Christmas Eve that delayed thousands of flights nationwide and caused hazardous road conditions.&lt;/p&gt;&lt;p&gt;In the north-east, heavy rain starting overnight on Thursday could cause flooding from New York to Maine during one of the busiest travel seasons of the year.&lt;/p&gt; &lt;a href="https://www.theguardian.com/us-news/2026/dec/24/christmas-storm-us"&gt;Continue reading...&lt;/a&gt;</description>
//      <category domain="https://www.theguardian.com/us-news/us-news">US news</category>
//      <category domain="https://www.theguardian.com/world/world">World news</category>
//      <pubDate>Thu, 24 Dec 2026 22:30:27 GMT</pubDate>
//      <guid>https://www.theguardian.com/us-news/2026/dec/24/christmas-storm-us</guid>
//      <media:content width="140" url="https://i.guim.co.uk/img/media/6764b66f71ac1c270628e35077c376bbb072319c/388_0_3878_3103/master/3878.jpg?width=140&amp;quality=85&amp;auto=format&amp;fit=max&amp;s=59b04497af7f08d6d87af4c3b08eb5ae">
//        <media:credit scheme="urn:ebu">Photograph: Stephen Maturen/Getty Images</media:credit>
//      </media:content>
//      <media:content width="460" url="https://i.guim.co.uk/img/media/6764b66f71ac1c270628e35077c376bbb072319c/388_0_3878_3103/master/3878.jpg?width=460&amp;quality=85&amp;auto=format&amp;fit=max&amp;s=ad4f7be7a335c0ec3821dfd42c5e3ac7">
//        <media:credit scheme="urn:ebu">Photograph: Stephen Maturen/Getty Images</media:credit>
//      </media:content>
//      <media:content width="700" url="https://i.guim.co.uk/img/media/6764b66f71ac1c270628e35077c376bbb072319c/388_0_3878_3103/master/3878.jpg?width=700&amp;quality=85&amp;auto=format&amp;fit=max&amp;s=de79a08511f38d43442618a6ef4bb2c5">
//        <media:credit scheme="urn:ebu">Photograph: Stephen Maturen/Getty Images</media:credit>
//      </media:content>
//      <dc:creator>Keely Aouga and agencies</dc:creator>
//      <dc:date>2026-12-24T22:30:27Z</dc:date>
//    </item>

type RSS struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Channel Channel  `xml:"channel"`
}

type Channel struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	Language    string `xml:"language"`
	Copyright   string `xml:"copyright"`
	PubDate     string `xml:"pubDate"`
	Image       Image  `xml:"image"`
	Items       []Item `xml:"item"`
}

type Image struct {
	Title string `xml:"title"`
	URL   string `xml:"url"`
	Link  string `xml:"link"`
}

type Item struct {
	Title       string     `xml:"title"`
	Link        string     `xml:"link"`
	Description string     `xml:"description"`
	Categories  []Category `xml:"category"`
	PubDate     string     `xml:"pubDate"`
	GUID        string     `xml:"guid"`
	Media       []Media    `xml:"http://search.yahoo.com/mrss/ content"`
}

type Category struct {
	Name   string `xml:",chardata"`
	Domain string `xml:"domain,attr"`
}

type Media struct {
	Width int    `xml:"width,attr"`
	URL   string `xml:"url,attr"`
}

func New(endpoint *url.URL) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		endpoint: endpoint,
	}
}
