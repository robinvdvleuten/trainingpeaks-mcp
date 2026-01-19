/**
 * TrainingPeaks Authentication Manager
 *
 * Uses Playwright to automate login and capture auth token
 */

import { chromium, type Browser, type BrowserContext } from "playwright";
import type { AuthCredentials, AuthToken } from "./types";

const LOGIN_URL = "https://home.trainingpeaks.com/login";
const API_BASE = "tpapi.trainingpeaks.com";
const USER_API = "https://tpapi.trainingpeaks.com/users/v3/user";

export class AuthManager {
  private credentials: AuthCredentials;
  private token: AuthToken | null = null;
  private browser: Browser | null = null;
  private context: BrowserContext | null = null;
  private headless: boolean;

  constructor(credentials: AuthCredentials, headless = true) {
    this.credentials = credentials;
    this.headless = headless;
  }

  async authenticate(): Promise<string> {
    if (this.token && !this.isTokenExpired()) {
      return this.token.token;
    }

    this.browser = await chromium.launch({ headless: this.headless });
    this.context = await this.browser.newContext();
    const page = await this.context.newPage();

    let capturedToken: string | null = null;

    // Intercept API requests to capture the auth token
    page.on("request", (request) => {
      if (capturedToken) return;

      const url = request.url();
      if (url.includes(API_BASE)) {
        const authHeader = request.headers()["authorization"];
        if (authHeader?.startsWith("Bearer ")) {
          capturedToken = authHeader.substring(7);
        }
      }
    });

    try {
      await page.goto(LOGIN_URL, { waitUntil: "domcontentloaded", timeout: 60000 });
      await page.waitForSelector('input[name="Username"]', { timeout: 30000 });

      // Handle cookie consent popup
      try {
        const acceptButton = page.locator("#onetrust-accept-btn-handler");
        await acceptButton.click({ timeout: 5000 });
      } catch {
        // Cookie popup may not appear
      }

      // Fill credentials and submit
      await page.fill('input[name="Username"]', this.credentials.username);
      await page.fill('input[name="Password"]', this.credentials.password);

      await Promise.all([
        page.waitForNavigation({ timeout: 60000 }),
        page.click('button[type="submit"]'),
      ]);

      // Check for login errors
      const currentUrl = page.url();
      if (currentUrl.includes("login")) {
        const errorMsg = await page
          .locator('.error-message, .alert-danger, [class*="error"]')
          .textContent()
          .catch(() => null);
        throw new Error(
          errorMsg ? `Login failed: ${errorMsg}` : "Login failed - still on login page",
        );
      }

      // Brief wait for API calls to be captured
      await page.waitForTimeout(1000);

      if (!capturedToken) {
        // Try cookie fallback
        const cookies = await this.context.cookies();
        const authCookie = cookies.find((c) => c.name === "Production_tpAuth");
        if (authCookie) {
          capturedToken = authCookie.value;
        }
      }

      if (!capturedToken) {
        throw new Error("Failed to capture authentication token");
      }

      // Fetch athleteId
      const userResponse = await fetch(USER_API, {
        headers: {
          Authorization: `Bearer ${capturedToken}`,
          Accept: "application/json",
        },
      });

      if (!userResponse.ok) {
        throw new Error(`Failed to fetch user info: ${userResponse.status}`);
      }

      const userData = (await userResponse.json()) as {
        user?: { userId?: number };
        athletes?: Array<{ athleteId?: number }>;
      };

      const athleteId = userData.athletes?.[0]?.athleteId ?? userData.user?.userId ?? 0;

      this.token = {
        token: capturedToken,
        athleteId,
        expiresAt: new Date(Date.now() + 23 * 60 * 60 * 1000), // 23 hours (tokens last ~24h)
      };

      return this.token.token;
    } finally {
      await this.cleanup();
    }
  }

  async refreshToken(): Promise<string> {
    this.token = null;
    return this.authenticate();
  }

  getToken(): string | null {
    if (this.token && !this.isTokenExpired()) {
      return this.token.token;
    }
    return null;
  }

  getAthleteId(): number | null {
    return this.token?.athleteId ?? null;
  }

  getAuthToken(): AuthToken | null {
    return this.token;
  }

  setAuthToken(token: AuthToken): void {
    this.token = token;
  }

  isTokenExpired(): boolean {
    if (!this.token?.expiresAt) {
      return true;
    }
    return this.token.expiresAt <= new Date();
  }

  private async cleanup(): Promise<void> {
    if (this.context) {
      await this.context.close();
      this.context = null;
    }
    if (this.browser) {
      await this.browser.close();
      this.browser = null;
    }
  }

  async close(): Promise<void> {
    await this.cleanup();
    this.token = null;
  }
}

export function createAuthManager(credentials: AuthCredentials, headless = true): AuthManager {
  return new AuthManager(credentials, headless);
}
