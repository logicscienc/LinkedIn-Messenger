package auth

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"

	"robot/config"
	"robot/stealth"
)

func Login(page *rod.Page, creds config.Credentials) (AuthResult, error) {
	forceFresh := os.Getenv("FORCE_FRESH_LOGIN") == "true"

	// 1️⃣ Try cookie reuse
	// 1️⃣ Try cookie reuse
if !forceFresh && loadCookies(page) {
	log.Println("✅ Session restored using cookies")

	// Give LinkedIn a moment after reload
	time.Sleep(2 * time.Second)

	if isAlreadyLoggedIn(page) {
		log.Println("ℹ️ Already logged in via cookies")
		return AuthSuccess, nil
	}

	log.Println("⚠️ Cookies invalid, falling back to manual login")
}


	log.Println("➡️ Proceeding with manual login")
page.MustWaitLoad()


	// 2️⃣ Detect login form safely
	username, err := page.Timeout(5 * time.Second).Element(`#username`)
	if err != nil {
		// Could be already logged in via session
		if isAlreadyLoggedIn(page) {
			log.Println("ℹ️ Already logged in")
			return AuthSuccess, nil
		}
		log.Println("❌ Username field not found — login page not reachable")
		return AuthUnknownFailure, errors.New("login form not found")
	}

	// 3️⃣ Enter credentials with human-like delays
	stealth.HumanDelay(1000, 2000)
	username.MustInput(creds.Email)

	stealth.HumanDelay(800, 1500)
	page.MustElement(`#password`).MustInput(creds.Password)

	stealth.HumanDelay(1000, 2000)
	page.MustElement(`button[type="submit"]`).MustClick()

	// 4️⃣ Wait for feed-specific element to ensure full login
	page.Timeout(10 * time.Second).MustElement("div.feed-shared-update-v2") // wait for first post

	// 5️⃣ Short delay to allow LinkedIn to finalize cookies
	time.Sleep(2 * time.Second)

	// 6️⃣ Save cookies now that login is complete
	saveCookies(page)

	// 7️⃣ Check login result
	if isLoginSuccessful(page) {
		log.Println("✅ Login successful")
		return AuthSuccess, nil
	}

	if isInvalidCredentials(page) {
		log.Println("❌ Invalid LinkedIn credentials")
		return AuthInvalidCredentials, errors.New("invalid credentials")
	}

	if isCheckpoint(page) {
		log.Println("⚠️ Security checkpoint detected (2FA/CAPTCHA)")
		return AuthCheckpoint, errors.New("checkpoint detected")
	}

	return AuthUnknownFailure, nil
}


// ---------------- Cookie helpers ----------------

func loadCookies(page *rod.Page) bool {
	if _, err := os.Stat("state/cookies.json"); err != nil {
		return false
	}

	log.Println("Loading saved cookies...")

	file, err := os.Open("state/cookies.json")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var cookies []*proto.NetworkCookie
	json.NewDecoder(file).Decode(&cookies)

	var params []*proto.NetworkCookieParam
	for _, c := range cookies {
		params = append(params, &proto.NetworkCookieParam{
			Name:     c.Name,
			Value:    c.Value,
			Domain:   c.Domain,
			Path:     c.Path,
			Expires:  c.Expires,
			HTTPOnly: c.HTTPOnly,
			Secure:   c.Secure,
			SameSite: c.SameSite,
		})
	}

	proto.NetworkSetCookies{Cookies: params}.Call(page)

	log.Println("✅ Cookies loaded, refreshing page...")
	page.MustReload()
	page.MustWaitLoad()

	return true
}

func saveCookies(page *rod.Page) {
	cookies := page.MustCookies()

	os.MkdirAll("state", os.ModePerm)
	file, err := os.Create("state/cookies.json")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	json.NewEncoder(file).Encode(cookies)
	log.Println("✅ Cookies saved for next session")
}

// ---------------- Login state helpers ----------------

func isLoginSuccessful(page *rod.Page) bool {
	url := page.MustInfo().URL
	return strings.Contains(url, "/feed")
}

func isInvalidCredentials(page *rod.Page) bool {
	// Check for LinkedIn login error messages using XPath
	return page.MustHasX(`//*[contains(text(), "Wrong password")]`) ||
		page.MustHasX(`//*[contains(text(), "Couldn't find")]`)
}


func isAlreadyLoggedIn(page *rod.Page) bool {
	url := page.MustInfo().URL

	// 1️⃣ Quick URL check
	if strings.Contains(url, "linkedin.com/feed") {
		return true
	}

	// 2️⃣ Look for feed-specific element (first post container)
	feedVisible, _, _ := page.Timeout(5 * time.Second).Has("div.feed-shared-update-v2")
	if feedVisible {
		return true
	}

	// 3️⃣ Optional: detect top nav profile button as a fallback
	profileBtn, _, _ := page.Timeout(3 * time.Second).Has("img.global-nav__me-photo")
	if profileBtn {
		return true
	}

	// Not logged in
	return false
}




func isCheckpoint(page *rod.Page) bool {
	return page.MustHasX(`//*[contains(text(), "Enter code")]`) ||
		page.MustHasX(`//*[contains(text(), "captcha")]`) ||
		page.MustHasX(`//*[contains(text(), "verification")]`)
}




