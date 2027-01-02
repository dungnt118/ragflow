import { WidgetV2Entry } from '@/ext/widget-v2';

const ChatWidget = () => {
  return (
    <div
      style={{
        background: 'transparent',
        margin: 0,
        padding: 0,
      }}
    >
      <style>{`
        html, body { 
          background: transparent !important; 
          margin: 0; 
          padding: 0; 
        }
        #root {
          background: transparent !important;
        }
      `}</style>
      <WidgetV2Entry />
    </div>
  );
};

export default ChatWidget;
