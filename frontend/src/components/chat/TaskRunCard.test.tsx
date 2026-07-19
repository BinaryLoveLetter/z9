import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it, vi } from 'vitest'
import TaskRunCard from './TaskRunCard'
import { restoreSessionMessages } from './sessionRestore'

vi.mock('../../i18n', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
  }),
}))

describe('TaskRunCard', () => {
  it('surfaces runtime transparency in the summary row', () => {
    const html = renderToStaticMarkup(
      <TaskRunCard
        running={false}
        taskTitle="Improve runner visibility"
        messages={[
          {
            id: 'tool-1',
            role: 'tool',
            content: '',
            toolName: 'shell_command',
            toolInput: { command: 'npm test' },
            timestamp: 1000,
            runId: 'run-1',
          },
          {
            id: 'tool-result-1',
            role: 'tool_result',
            content: 'passed',
            toolName: 'shell_command',
            timestamp: 3000,
            runId: 'run-1',
          },
          {
            id: 'final-report',
            role: 'system',
            content: '任务结束：已完成\n改动文件：frontend/src/components/chat/TaskRunCard.tsx',
            runStatus: 'done',
            runId: 'run-1',
            actions: [
              { label: '查看活动', tab: 'agents' },
              { label: '查看变更', tab: 'changes' },
            ],
            timestamp: 4000,
          },
        ]}
      />,
    )

    expect(html).toContain('shell_command')
    expect(html).toContain('runCard.toolCalls')
    expect(html).toContain('查看活动')
    expect(html).toContain('任务结束：已完成')
  })

  it('renders image evidence restored from historical tool results', () => {
    const messages = restoreSessionMessages({
      messages: [
        {
          id: 'historical-screenshot',
          role: 'tool_result',
          content: 'captured',
          tool_name: 'browser_screenshot',
          tool_call_id: 'call-screenshot',
          run_id: 'run-history',
          images: [{ url: 'data:image/png;base64,QUJD', detail: 'high' }],
        },
      ],
      run_events: [
        {
          id: 'run-history-failed',
          event: 'task_run',
          run_id: 'run-history',
          status: 'failed',
          message: 'capture failed after collecting evidence',
        },
      ],
    })

    const html = renderToStaticMarkup(
      <TaskRunCard messages={messages} running={false} taskTitle="Inspect account" />,
    )

    expect(html).toContain('<img')
    expect(html).toContain('src="data:image/png;base64,QUJD"')
    expect(html).toContain('alt="browser_screenshot evidence 1"')
  })
})
