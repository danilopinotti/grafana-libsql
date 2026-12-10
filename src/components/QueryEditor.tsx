import React from 'react';
import { CodeEditor, Combobox, InlineField, Input, Stack } from '@grafana/ui';
import { QueryEditorProps } from '@grafana/data';
import { DataSource } from '../datasource';
import { MyDataSourceOptions, MyQuery, QueryFormat } from '../types';

type Props = QueryEditorProps<DataSource, MyQuery, MyDataSourceOptions>;

const FORMAT_OPTIONS: Array<{ label: string; value: QueryFormat; description: string }> = [
  { label: 'Table', value: 'table', description: 'One frame with a field per column' },
  {
    label: 'Time series',
    value: 'time_series',
    description: 'Wide frame: time column plus every numeric column',
  },
];

export function QueryEditor({ query, onChange, onRunQuery }: Props) {
  const format = query.format ?? 'table';

  const onSQLChange = (rawSql: string) => {
    onChange({ ...query, rawSql });
  };

  const onFormatChange = (option: { value?: QueryFormat } | null) => {
    onChange({ ...query, format: option?.value ?? 'table' });
    onRunQuery();
  };

  const onTimeColumnChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    onChange({ ...query, timeColumn: event.target.value });
  };

  return (
    <Stack direction="column" gap={1}>
      <Stack gap={1}>
        <InlineField label="Format" labelWidth={14} tooltip="How result rows are converted into Grafana frames.">
          <Combobox<QueryFormat>
            id="query-editor-format"
            width={20}
            options={FORMAT_OPTIONS}
            value={format}
            onChange={onFormatChange}
          />
        </InlineField>

        {format === 'time_series' && (
          <InlineField
            label="Time column"
            labelWidth={14}
            tooltip="Column used as the time index. Leave empty to auto-detect a timestamp column."
          >
            <Input
              id="query-editor-time-column"
              width={24}
              value={query.timeColumn ?? ''}
              placeholder="auto"
              onChange={onTimeColumnChange}
              onBlur={onRunQuery}
            />
          </InlineField>
        )}
      </Stack>

      <CodeEditor
        language="sql"
        height={200}
        showMiniMap={false}
        showLineNumbers
        value={query.rawSql ?? ''}
        onChange={onSQLChange}
        onBlur={onRunQuery}
        onSave={onRunQuery}
      />
    </Stack>
  );
}
