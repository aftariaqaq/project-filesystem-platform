import { render, screen } from "@testing-library/react";
import { App } from "./App";

test("renders the connect entry point", () => {
  render(<App />);
  expect(screen.getByText(/连接平台/i)).toBeInTheDocument();
});