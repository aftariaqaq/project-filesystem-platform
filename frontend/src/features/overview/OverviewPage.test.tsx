import { render, screen } from "@testing-library/react";
import { App } from "../../App";
import { CONNECTION_PROFILE_STORAGE_KEY } from "../../lib/storage/connectionProfile";

beforeEach(() => {
  window.localStorage.clear();
  window.history.replaceState({}, "", "/");
});

test("renders the shell navigation and overview when a saved connection exists", async () => {
  window.localStorage.setItem(
    CONNECTION_PROFILE_STORAGE_KEY,
    JSON.stringify({
      baseUrl: "http://127.0.0.1:9424",
      tokens: {
        control: "control-token",
        data: "data-token",
        collection: "collection-token",
        admin: "admin-token"
      }
    })
  );

  render(<App />);

  expect(await screen.findByRole("link", { name: /总览/i })).toBeInTheDocument();
  expect(screen.getByRole("link", { name: /项目/i })).toBeInTheDocument();
  expect(screen.getByRole("link", { name: /工作区/i })).toBeInTheDocument();
  expect(screen.getByRole("link", { name: /运维/i })).toBeInTheDocument();
  expect(screen.getByText("http://127.0.0.1:9424")).toBeInTheDocument();
});