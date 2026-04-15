interface TemplateEditorProps {
  value: string;
  onChange: (value: string) => void;
}

export function TemplateEditor({ value, onChange }: TemplateEditorProps) {
  return (
    <label className="field">
      <span>工作区模板 JSON</span>
      <textarea
        className="template-editor"
        value={value}
        onChange={(event) => onChange(event.target.value)}
        spellCheck={false}
        rows={18}
      />
    </label>
  );
}