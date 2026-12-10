import React, { ChangeEvent } from 'react';
import { Alert, InlineField, Input, SecretInput, Stack } from '@grafana/ui';
import { DataSourcePluginOptionsEditorProps } from '@grafana/data';
import { MyDataSourceOptions, MySecureJsonData } from '../types';

interface Props extends DataSourcePluginOptionsEditorProps<MyDataSourceOptions, MySecureJsonData> {}

export function ConfigEditor(props: Props) {
  const { onOptionsChange, options } = props;
  const { jsonData, secureJsonFields, secureJsonData } = options;

  const onURLChange = (event: ChangeEvent<HTMLInputElement>) => {
    onOptionsChange({
      ...options,
      jsonData: {
        ...jsonData,
        url: event.target.value.trim(),
      },
    });
  };

  const onAuthTokenChange = (event: ChangeEvent<HTMLInputElement>) => {
    onOptionsChange({
      ...options,
      secureJsonData: {
        ...secureJsonData,
        authToken: event.target.value,
      },
    });
  };

  const onResetAuthToken = () => {
    onOptionsChange({
      ...options,
      secureJsonFields: {
        ...secureJsonFields,
        authToken: false,
      },
      secureJsonData: {
        ...secureJsonData,
        authToken: '',
      },
    });
  };

  return (
    <Stack direction="column" gap={2}>
      <InlineField
        label="URL"
        labelWidth={14}
        interactive
        required
        tooltip="libsql:// or https:// for a remote database, ws:// for a websocket endpoint."
      >
        <Input
          id="config-editor-url"
          onChange={onURLChange}
          value={jsonData.url ?? ''}
          placeholder="libsql://my-database-my-org.turso.io"
          width={50}
        />
      </InlineField>

      <InlineField
        label="Auth token"
        labelWidth={14}
        interactive
        tooltip="Turso database token, or the token of your own libsql/sqld server. Stored encrypted and used only by the backend."
      >
        <SecretInput
          id="config-editor-auth-token"
          isConfigured={Boolean(secureJsonFields?.authToken)}
          value={secureJsonData?.authToken ?? ''}
          placeholder="eyJhbGciOi..."
          width={50}
          onReset={onResetAuthToken}
          onChange={onAuthTokenChange}
        />
      </InlineField>

      <Alert severity="info" title="Supported targets">
        <Stack direction="column" gap={0}>
          <span>
            <code>libsql://&lt;db&gt;-&lt;org&gt;.turso.io</code> — Turso over HTTPS (auth token required)
          </span>
          <span>
            <code>https://&lt;host&gt;</code> or <code>ws://&lt;host&gt;:8080</code> — self-hosted libsql-server (sqld)
          </span>
        </Stack>
      </Alert>
    </Stack>
  );
}
