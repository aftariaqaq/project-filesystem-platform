import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ConnectPage } from "./ConnectPage";
import {
  CONNECTION_PROFILE_STORAGE_KEY,
  loadConnectionProfile
} from "../../lib/storage/connectionProfile";

beforeEach(() => {
  window.localStorage.clear();
});

test("accepts base url plus four tokens and persists the connection profile", async () => {
  const user = userEvent.setup();
  const onConnected = vi.fn();

  render(<ConnectPage onConnected={onConnected} />);

  await user.clear(screen.getByLabelText(/api 基础地址/i));
  await user.type(screen.getByLabelText(/api 基础地址/i), "http://127.0.0.1:9424");
  await user.type(screen.getByLabelText(/控制面 token/i), "control-token");
  await user.type(screen.getByLabelText(/数据面 token/i), "data-token");
  await user.type(screen.getByLabelText(/采集面 token/i), "collection-token");
  await user.type(screen.getByLabelText(/管理面 token/i), "admin-token");
  await user.click(screen.getByRole("button", { name: /保存连接/i }));

  expect(window.localStorage.getItem(CONNECTION_PROFILE_STORAGE_KEY)).not.toBeNull();

  const saved = loadConnectionProfile();
  expect(saved?.baseUrl).toBe("http://127.0.0.1:9424");
  expect(saved?.tokens.control).toBe("control-token");
  expect(saved?.tokens.data).toBe("data-token");
  expect(saved?.tokens.collection).toBe("collection-token");
  expect(saved?.tokens.admin).toBe("admin-token");
  expect(onConnected).toHaveBeenCalledWith(saved);
});