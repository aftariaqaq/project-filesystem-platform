import { useMemo, useState } from "react";
import {
  createDefaultConnectionProfile,
  DEFAULT_API_BASE_URL,
  loadConnectionProfile,
  saveConnectionProfile,
  type ConnectionProfile,
  type Surface
} from "../../lib/storage/connectionProfile";

interface ConnectPageProps {
  onConnected?: (profile: ConnectionProfile) => void;
}

const tokenFields: Array<{ key: Surface; label: string }> = [
  { key: "control", label: "控制面 Token" },
  { key: "data", label: "数据面 Token" },
  { key: "collection", label: "采集面 Token" },
  { key: "admin", label: "管理面 Token" }
];

export function ConnectPage({ onConnected }: ConnectPageProps) {
  const initialProfile = useMemo(
    () => loadConnectionProfile() ?? createDefaultConnectionProfile(),
    []
  );
  const [profile, setProfile] = useState(initialProfile);
  const [savedMessage, setSavedMessage] = useState(
    initialProfile.baseUrl === DEFAULT_API_BASE_URL && Object.values(initialProfile.tokens).every((value) => value === "")
      ? ""
      : "已加载本地连接配置。"
  );

  function updateToken(surface: Surface, value: string) {
    setProfile((current) => ({
      ...current,
      tokens: {
        ...current.tokens,
        [surface]: value
      }
    }));
  }

  function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const saved = saveConnectionProfile(profile);
    setSavedMessage("连接配置已保存到本地。");
    onConnected?.(saved);
  }

  return (
    <main className="app-root">
      <section className="hero-card">
        <p className="eyebrow">项目文件系统门户</p>
        <h1>连接平台</h1>
        <p className="hero-copy">
          配置 API 基础地址，以及平台使用的四类 Token。
        </p>
        <form className="connect-form" onSubmit={handleSubmit}>
          <label className="field" htmlFor="connect-base-url">
            <span>API 基础地址</span>
            <input
              id="connect-base-url"
              name="baseUrl"
              type="text"
              value={profile.baseUrl}
              onChange={(event) =>
                setProfile((current) => ({
                  ...current,
                  baseUrl: event.target.value
                }))
              }
            />
          </label>
          {tokenFields.map((field) => (
            <label className="field" htmlFor={`connect-${field.key}-token`} key={field.key}>
              <span>{field.label}</span>
              <input
                id={`connect-${field.key}-token`}
                name={`${field.key}Token`}
                type="password"
                value={profile.tokens[field.key]}
                onChange={(event) => updateToken(field.key, event.target.value)}
              />
            </label>
          ))}
          <div className="form-actions">
            <button type="submit">保存连接</button>
            {savedMessage ? <p className="saved-message">{savedMessage}</p> : null}
          </div>
        </form>
      </section>
    </main>
  );
}