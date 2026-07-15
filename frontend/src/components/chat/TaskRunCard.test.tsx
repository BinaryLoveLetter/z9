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
