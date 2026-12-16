package configs

var OriginsDev = []string{"http://localhost:3000", "http://localhost:3001"}
var OriginsProd = []string{"https://ocboapps.davaocity.gov.ph", "https://esign.patalcala.com", "https://ocboapps.patalcala.com"}

var Methods = []string{"GET", "POST", "OPTIONS", "DELETE"}
var Headers = []string{"Origin", "OCBO-Token", "Content-Length", "Content-Type", "X-Server", "Authorization"}
var Expose = []string{"Content-Length"}

const Credentials = true
const MaxAge = 86400
