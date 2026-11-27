import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormMessage,
} from '@/components/ui/form';
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip';
import { useGetMcpServer } from '@/hooks/use-mcp-request';
import useGraphStore from '@/pages/agent/store';
import { Routes } from '@/routes';
import { zodResolver } from '@hookform/resolvers/zod';
import { ExternalLink, Info } from 'lucide-react';
import { memo } from 'react';
import { useForm } from 'react-hook-form';
import { z } from 'zod';
import { MCPCard } from './mcp-card';
import { useValues } from './use-values';
import { useWatchFormChange } from './use-watch-change';

const FormSchema = z.object({
  items: z.array(z.string()),
});

function MCPForm() {
  const clickedToolId = useGraphStore((state) => state.clickedToolId);
  const values = useValues();
  const form = useForm({
    defaultValues: values,
    resolver: zodResolver(FormSchema),
  });
  const { data } = useGetMcpServer(clickedToolId);
  const isDynamicAuth = data.variables?.auth_policy?.mode === 'dynamic';

  useWatchFormChange(form);

  return (
    <Form {...form}>
      <form
        className="space-y-6 p-4"
        onSubmit={(e) => {
          e.preventDefault();
        }}
      >
        <Card className="bg-background-highlight p-5">
          <CardHeader className="p-0 pb-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="break-words">{data.name}</span>
              <div className="flex items-center gap-1.5 shrink-0">
                <span
                  className={
                    isDynamicAuth
                      ? 'rounded px-1.5 py-0.5 text-[11px] font-medium bg-accent-primary/10 text-accent-primary'
                      : 'rounded px-1.5 py-0.5 text-[11px] font-medium bg-bg-input text-text-secondary'
                  }
                >
                  {isDynamicAuth ? 'Dynamic Auth' : 'Static Auth'}
                </span>
                <Tooltip>
                  <TooltipTrigger asChild>
                    <button
                      type="button"
                      aria-label="MCP authentication mode details"
                      className="inline-flex size-6 items-center justify-center rounded text-text-secondary hover:text-text-primary focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-accent-primary cursor-help"
                    >
                      <Info className="size-3.5" />
                    </button>
                  </TooltipTrigger>
                  <TooltipContent className="max-w-xs text-xs leading-relaxed">
                    Authentication mode (Static Auth vs Dynamic Auth) is
                    configured at the workspace MCP Server level in Settings →
                    MCP, not per Agent node. Static Auth always uses the saved
                    server token and ignores any chat X-MCP-Authorization header
                    (no override). Dynamic Auth requires X-MCP-Authorization at
                    runtime.
                  </TooltipContent>
                </Tooltip>
              </div>
            </div>
          </CardHeader>
          <CardContent className="p-0 space-y-3 text-sm">
            <div>
              <span className="pr-2">URL:</span>
              <a href={data.url} className="text-accent-primary break-all">
                {data.url}
              </a>
            </div>
            <div className="flex flex-wrap items-center justify-between gap-2 border-t border-border-button/60 pt-2.5 text-xs">
              <span className="text-text-secondary">
                {isDynamicAuth
                  ? 'Configured as Dynamic Auth at workspace level.'
                  : 'Static token ignores chat X-MCP-Authorization headers.'}
              </span>
              <a
                href={`${Routes.UserSetting}${Routes.Mcp}`}
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1.5 rounded-md border border-border-button bg-bg-card px-2.5 py-1.5 font-medium text-accent-primary hover:bg-bg-input transition-colors"
              >
                <span>Manage Auth Mode in Settings → MCP</span>
                <ExternalLink className="size-3.5 shrink-0" />
              </a>
            </div>
          </CardContent>
        </Card>
        {isDynamicAuth && (
          <div className="rounded-md border border-state-warning/30 bg-state-warning/10 p-3 text-xs text-text-primary space-y-1">
            <div>
              <strong>Dynamic Outbound Auth:</strong> tools require{' '}
              <code>X-MCP-Authorization</code> from the session at runtime and
              are silently omitted when absent.
            </div>
            <div className="text-text-secondary">
              Note: Each chat/API request carries a single{' '}
              <code>X-MCP-Authorization</code> credential; if an agent attaches
              multiple Dynamic MCP servers, they must accept the same session
              credential.
            </div>
          </div>
        )}
        <FormField
          control={form.control}
          name="items"
          render={() => (
            <FormItem className="space-y-2">
              {Object.entries(data.variables?.tools || {}).map(
                ([name, mcp]) => (
                  <FormField
                    key={name}
                    control={form.control}
                    name="items"
                    render={({ field }) => {
                      return (
                        <FormItem
                          key={name}
                          className="flex flex-row items-center gap-2"
                        >
                          <FormControl>
                            <MCPCard key={name} data={{ ...mcp, name }}>
                              <Checkbox
                                className="translate-y-0.5"
                                checked={field.value?.includes(name)}
                                onCheckedChange={(checked) => {
                                  return checked
                                    ? field.onChange([...field.value, name])
                                    : field.onChange(
                                        field.value?.filter(
                                          (value) => value !== name,
                                        ),
                                      );
                                }}
                              />
                            </MCPCard>
                          </FormControl>
                        </FormItem>
                      );
                    }}
                  />
                ),
              )}
              <FormMessage />
            </FormItem>
          )}
        />
      </form>
    </Form>
  );
}

export default memo(MCPForm);
