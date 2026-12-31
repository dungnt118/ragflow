/*
 *  Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
 *
 *  Licensed under the Apache License, Version 2.0 (the "License");
 *  you may not use this file except in compliance with the License.
 *  You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 *  Unless required by applicable law or agreed to in writing, software
 *  distributed under the License is distributed on an "AS IS" BASIS,
 *  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 */

import {
  HeaderWidgetParentOrigin,
  installWidgetParentOriginHeader,
  resolveWidgetParentOrigin,
} from '../widget-parent-origin';

const Self = 'http://localhost:3060';
const Parent = 'http://mulberrylane.sandbox.demego.vn:3000';

function fakeWindow({
  framed = true,
  ancestors,
  referrer = '',
}: {
  framed?: boolean;
  ancestors?: string[];
  referrer?: string;
}) {
  const fetchSpy = jest.fn().mockResolvedValue(undefined);
  const headerSpy = jest.fn();
  class FakeXhr {
    open() {}
    send() {}
    setRequestHeader(name: string, value: string) {
      headerSpy(name, value);
    }
  }
  const win: any = {
    location: {
      origin: Self,
      href: `${Self}/chats/widget?shared_id=a1`,
      ancestorOrigins: ancestors,
    },
    document: { referrer },
    fetch: fetchSpy,
    XMLHttpRequest: FakeXhr,
  };
  win.parent = framed ? {} : win;
  return { win: win as Window & typeof globalThis, fetchSpy, headerSpy };
}

describe('resolveWidgetParentOrigin', () => {
  it('prefers ancestorOrigins over the referrer', () => {
    const { win } = fakeWindow({
      ancestors: [Parent],
      referrer: `${Self}/chats/widget`,
    });
    expect(resolveWidgetParentOrigin(win)).toBe(Parent);
  });

  it('falls back to the normalized referrer origin', () => {
    const { win } = fakeWindow({ referrer: `${Parent}/dashboard?x=1` });
    expect(resolveWidgetParentOrigin(win)).toBe(Parent);
  });

  it('returns null when not framed, unknown or opaque', () => {
    expect(
      resolveWidgetParentOrigin(
        fakeWindow({ framed: false, referrer: Parent }).win,
      ),
    ).toBeNull();
    expect(resolveWidgetParentOrigin(fakeWindow({}).win)).toBeNull();
    expect(
      resolveWidgetParentOrigin(fakeWindow({ ancestors: ['null'] }).win),
    ).toBeNull();
  });
});

describe('installWidgetParentOriginHeader', () => {
  const sentHeader = (spy: jest.Mock) =>
    new Headers(spy.mock.calls.at(-1)?.[1]?.headers).get(
      HeaderWidgetParentOrigin,
    );

  it('adds the header to same-origin bot fetch calls and keeps others', async () => {
    const { win, fetchSpy } = fakeWindow({ ancestors: [Parent] });
    installWidgetParentOriginHeader(win);

    await win.fetch('/api/v1/agentbots/a1/completions', {
      headers: { Authorization: 'Bearer t' },
    });
    expect(sentHeader(fetchSpy)).toBe(Parent);
    expect(
      new Headers(fetchSpy.mock.calls[0][1].headers).get('Authorization'),
    ).toBe('Bearer t');

    await win.fetch(`${Self}/api/v1/chatbots/d1/info`);
    expect(sentHeader(fetchSpy)).toBe(Parent);

    await win.fetch('/api/v1/agents/a1');
    expect(sentHeader(fetchSpy)).toBeNull();

    await win.fetch('https://third.example.com/api/v1/agentbots/a1/inputs');
    expect(sentHeader(fetchSpy)).toBeNull();
  });

  it('adds the header to same-origin bot XHR calls only', () => {
    const { win, headerSpy } = fakeWindow({ ancestors: [Parent] });
    installWidgetParentOriginHeader(win);

    const bot = new win.XMLHttpRequest();
    bot.open('GET', '/api/v1/agentbots/a1/inputs');
    bot.send();
    expect(headerSpy.mock.calls).toEqual([[HeaderWidgetParentOrigin, Parent]]);

    headerSpy.mockClear();
    const other = new win.XMLHttpRequest();
    other.open('GET', '/api/v1/users/me');
    other.send();
    expect(headerSpy).not.toHaveBeenCalled();
  });

  it('leaves transports untouched outside an iframe', () => {
    const { win, fetchSpy } = fakeWindow({ framed: false });
    installWidgetParentOriginHeader(win);
    expect(win.fetch).toBe(fetchSpy);
  });
});
