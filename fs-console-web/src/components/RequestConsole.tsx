import { Card, Typography } from "antd";
import { TerminalSquare } from "lucide-react";

const { Text } = Typography;

interface RequestConsoleProps {
  title?: string;
  data: unknown;
}

export default function RequestConsole({
  title = "原始 JSON 响应",
  data
}: RequestConsoleProps) {
  return (
    <Card
      size="small"
      title={
        <>
          <TerminalSquare size={16} style={{ marginRight: 8, verticalAlign: -3 }} />
          {title}
        </>
      }
      styles={{ body: { padding: data ? 0 : 24, background: data ? "#111827" : undefined } }}
    >
      {data ? (
        <pre
          style={{
            margin: 0,
            padding: 12,
            color: "#e5e7eb",
            fontSize: 12,
            overflow: "auto",
            whiteSpace: "pre-wrap",
            wordBreak: "break-word"
          }}
        >
          {JSON.stringify(data, null, 2)}
        </pre>
      ) : (
        <Text type="secondary">当前还没有请求数据。</Text>
      )}
    </Card>
  );
}