import { browser } from "k6/browser";
import { sleep } from "k6";

export const options = {
  scenarios: {
    browser: {
      executor: "shared-iterations",
      options: {
        browser: {
          type: "chromium",
        },
      },
    },
  },
};

export default async function () {
  const page = await browser.newPage({
    colorScheme: "dark",
    viewport: {
      width: 1874,
      height: 400,
    },
  });

  try {
    await page.goto("http://localhost:8180/user/signin?lang=nl");
    await page.screenshot({
      path: "docs/screenshots/login-nl.png",
      fullPage: true,
    });

    await page.goto("http://localhost:8180/user/signin?lang=en");
    await page.screenshot({
      path: "docs/screenshots/login.png",
      fullPage: true,
    });

    await page.locator("#signin #username").type("john@example.org");
    await page.locator("#signin #password").type("john");

    await page.setViewportSize({
      height: 1200,
    });
    await Promise.all([page.click("button#signin"), page.waitForNavigation()]);

    // Hide the "application was updated" banner; it contains a build-specific
    // version string and should not end up in the screenshots.
    await page.evaluate(() => {
      const link = document.querySelector("#version-notification a[hx-post]");
      if (link) {
        link.click();
      }
    });
    sleep(1);
    await page.goto("http://localhost:8180/");

    await page.screenshot({ path: "docs/screenshots/dashboard.png" });

    // Let the browser decide the theme, so the light and dark screenshots
    // below differ.
    await page.goto("http://localhost:8180/user/profile");
    await page.locator("#theme").selectOption("browser");
    await Promise.all([
      page.waitForNavigation(),
      page.click("button#update-profile"),
    ]);
    sleep(0.5);

    const setLanguage = async (language) => {
      await page.goto("http://localhost:8180/user/profile");
      await page.locator("#language").selectOption(language);
      await Promise.all([
        page.waitForNavigation(),
        page.click("button#update-profile"),
      ]);
      sleep(0.5);
    };

    await setLanguage("nl");
    await page.screenshot({ path: "docs/screenshots/profile-nl.png" });

    await setLanguage("de");
    await page.screenshot({ path: "docs/screenshots/profile-de.png" });

    await setLanguage("fa");
    await page.screenshot({ path: "docs/screenshots/profile-fa.png" });

    await setLanguage("en");
    await page.screenshot({ path: "docs/screenshots/profile-en.png" });

    await page.setViewportSize({
      height: 800,
    });
    await page.goto("http://localhost:8180/workouts");
    await page.screenshot({ path: "docs/screenshots/workout_overview.png" });

    await page.goto("http://localhost:8180/daily?count=5");
    await page.screenshot({ path: "docs/screenshots/daily_overview.png" });

    const hideFooter = async () => {
      await page.evaluate(() => {
        const footer = document.querySelector(".footer");
        if (footer) {
          footer.style.display = "none";
        }
      });
    };

    await page.setViewportSize({
      height: 400,
    });
    await page.goto("http://localhost:8180/heatmap");
    sleep(3);
    await hideFooter();
    await page.screenshot({
      path: "docs/screenshots/heatmap.png",
      fullPage: true,
    });

    await page.emulateMedia({
      colorScheme: "light",
    });
    await page.goto("http://localhost:8180/heatmap");
    sleep(3);
    await hideFooter();
    await page.screenshot({
      path: "docs/screenshots/heatmap-light.png",
      fullPage: true,
    });
    await page.emulateMedia({
      colorScheme: "dark",
    });

    await page.goto("http://localhost:8180/statistics?since=forever");
    sleep(1);
    await hideFooter();
    await page.screenshot({
      path: "docs/screenshots/statistics.png",
      fullPage: true,
    });

    await page.emulateMedia({
      colorScheme: "light",
    });
    await page.goto("http://localhost:8180/statistics?since=forever");
    sleep(1);
    await hideFooter();
    await page.screenshot({
      path: "docs/screenshots/statistics-light.png",
      fullPage: true,
    });
    await page.emulateMedia({
      colorScheme: "dark",
    });

    await page.goto("http://localhost:8180/workouts/add");
    await page.screenshot({
      path: "docs/screenshots/upload_workouts.png",
      fullPage: true,
    });

    const options = page.locator("#manual #type");
    await options.selectOption("running");
    await page.waitForSelector("#manual #location");
    await page.locator("#manual #location").fill("brussels");
    await page.waitForSelector("#manual #address-results");
    await page.screenshot({
      path: "docs/screenshots/upload_workouts_manual.png",
      fullPage: true,
    });

    await page.emulateMedia({
      colorScheme: "dark",
    });

    await page.setViewportSize({
      width: 2000,
      height: 1500,
    });
    await page.goto("http://localhost:8180/workouts/15");
    await page.screenshot({
      path: "docs/screenshots/single_workout-dark.png",
    });
    await page.emulateMedia({
      colorScheme: "light",
    });
    await page.goto("http://localhost:8180/workouts/15");
    await page.screenshot({
      path: "docs/screenshots/single_workout-light.png",
    });

    // Create screenshots for responsive view
    await page.setViewportSize({
      width: 600,
      height: 2000,
    });
    await page.emulateMedia({
      colorScheme: "dark",
    });

    await page.goto("http://localhost:8180/");
    await page.screenshot({
      path: "docs/screenshots/dashboard-responsive.png",
    });

    await page.goto("http://localhost:8180/workouts/15");
    await page.screenshot({
      path: "docs/screenshots/single_workout-responsive.png",
    });

    await page.goto("http://localhost:8180/statistics?since=forever");
    await page.screenshot({
      path: "docs/screenshots/statistics-responsive.png",
    });
  } finally {
    await page.close();
  }
}
