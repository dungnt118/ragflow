import { render } from '@testing-library/react';
import React from 'react';

import HighLightMarkdown from '..';

jest.mock('@/constants/markdown-remark-plugins', () => ({
  MarkdownRemarkPlugins: [],
}));

jest.mock('react-markdown', () => ({
  __esModule: true,
  default: ({ children, rehypePlugins = [] }: any) => {
    const ReactLib = jest.requireActual('react');
    const { unified } = require('unified');
    const rehypeParse = require('rehype-parse').default;

    const processor = unified().use(rehypeParse, { fragment: true });
    for (const entry of rehypePlugins) {
      if (Array.isArray(entry) && typeof entry[0] === 'function') {
        processor.use(entry[0], entry[1]);
      }
    }

    const tree = processor.runSync(processor.parse(String(children ?? '')));
    const voidTags = new Set([
      'area',
      'base',
      'br',
      'col',
      'embed',
      'hr',
      'img',
      'input',
      'link',
      'meta',
      'param',
      'source',
      'track',
      'wbr',
    ]);
    const renderNode = (node: any, key: string): any => {
      if (node.type === 'text') return node.value;
      if (node.type === 'root') {
        return ReactLib.createElement(
          'div',
          { key },
          ...(node.children ?? []).map((child: any, idx: number) =>
            renderNode(child, `${key}-${idx}`),
          ),
        );
      }
      if (node.type === 'element') {
        const props: Record<string, any> = { key };
        for (const [prop, val] of Object.entries(node.properties ?? {})) {
          if (prop === 'className' && Array.isArray(val)) {
            props.className = val.join(' ');
          } else {
            props[prop] = val;
          }
        }
        if (voidTags.has(node.tagName)) {
          return ReactLib.createElement(node.tagName, props);
        }
        return ReactLib.createElement(
          node.tagName,
          props,
          ...(node.children ?? []).map((child: any, idx: number) =>
            renderNode(child, `${key}-${idx}`),
          ),
        );
      }
      return null;
    };

    return renderNode(tree, 'root');
  },
}));

jest.mock('react-syntax-highlighter', () => ({
  Prism: ({ children }: any) => {
    const react = jest.requireActual('react');
    return react.createElement('pre', null, children);
  },
}));

jest.mock('react-syntax-highlighter/dist/esm/styles/prism', () => ({
  oneDark: {},
  oneLight: {},
}));

jest.mock('rehype-katex', () => jest.fn());
jest.mock('rehype-raw', () => jest.fn());

jest.mock('../../theme-provider', () => ({
  useIsDarkTheme: () => false,
}));

describe('HighLightMarkdown', () => {
  it('sanitizes unsafe html before rendering', () => {
    const { container } = render(
      React.createElement(
        HighLightMarkdown,
        null,
        'hello <img src=x onerror="alert(1)" /><script>alert(1)</script><b>safe</b>',
      ),
    );

    // <b>safe</b> is allowed by DOMPurify default profile, so it should
    // render as a real <b> element with text "safe".
    expect(container.querySelector('b')?.textContent).toBe('safe');

    // <script> is removed entirely by DOMPurify.
    expect(container.querySelector('script')).toBeNull();

    // <img> is kept but its dangerous handler attribute must be stripped.
    // (DOMPurify default profile removes on* event attributes.)
    const imgs = container.querySelectorAll('img');
    imgs.forEach((img) => {
      expect(img.getAttribute('onerror')).toBeNull();
    });
  });

  it('strips html encoded as entities (preprocessLaTeX bypass)', () => {
    // preprocessLaTeX() decodes &lt;/&gt;/&amp; back to raw HTML before
    // rehypeRaw runs. Sanitization must occur AFTER preprocessLaTeX, so
    // a payload delivered as &lt;img onerror=...&gt; cannot survive.
    const { container } = render(
      React.createElement(
        HighLightMarkdown,
        null,
        '&lt;img src=x onerror="alert(1)" /&gt;&lt;script&gt;alert(1)&lt;/script&gt;safe',
      ),
    );

    // <script> entirely removed.
    expect(container.querySelector('script')).toBeNull();
    // <img> kept (allowed by default profile) but onerror must be stripped.
    container.querySelectorAll('img').forEach((img) => {
      expect(img.getAttribute('onerror')).toBeNull();
    });
    // The literal word "safe" should still be visible.
    expect(container.textContent).toContain('safe');
  });
});
