import {
  ConfirmDeleteDialog,
  ConfirmDeleteDialogNode,
} from '@/components/confirm-delete-dialog';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  ChatDropdownGuard,
  shouldShowChatDropdown,
} from '@/ee/pages/next-chats/chat-dropdown-guard';
import { useNavigatePage } from '@/hooks/logic-hooks/navigate-hooks';
import { useDeleteChat } from '@/hooks/use-chat-request';
import { IDialog } from '@/interfaces/database/chat';
import { Logs, PenLine, Trash2 } from 'lucide-react';
import { MouseEventHandler, PropsWithChildren, useCallback } from 'react';
import { useTranslation } from 'react-i18next';
import { useRenameChat } from './hooks/use-rename-chat';

export function ChatDropdown({
  chat,
  children,
  showChatRenameModal,
  showPrivilegeModal,
}: PropsWithChildren &
  Pick<ReturnType<typeof useRenameChat>, 'showChatRenameModal'> & {
    chat: IDialog;
    showPrivilegeModal(): void;
  }) {
  const { t } = useTranslation();
  const { deleteChat } = useDeleteChat();
  const { navigateToChatLogs } = useNavigatePage();

  const handleShowChatRenameModal: MouseEventHandler<HTMLDivElement> =
    useCallback(
      (e) => {
        e.stopPropagation();
        showChatRenameModal(chat);
      },
      [chat, showChatRenameModal],
    );

  const handleOpenChatLogs: MouseEventHandler<HTMLDivElement> = useCallback(
    (e) => {
      e.stopPropagation();
      navigateToChatLogs(chat.id)();
    },
    [chat.id, navigateToChatLogs],
  );

  const handleDelete: MouseEventHandler<HTMLDivElement> = useCallback(() => {
    deleteChat(chat.id);
  }, [chat.id, deleteChat]);

  if (!shouldShowChatDropdown(chat)) {
    return null;
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>{children}</DropdownMenuTrigger>
      <DropdownMenuContent>
        <ChatDropdownGuard
          chat={chat}
          showPrivilegeModal={showPrivilegeModal}
          manageItems={
            <>
              <DropdownMenuItem
                justifyBetween={false}
                onClick={handleShowChatRenameModal}
              >
                <PenLine /> {t('common.rename')}
              </DropdownMenuItem>
              <DropdownMenuItem
                justifyBetween={false}
                onClick={handleOpenChatLogs}
                data-testid={`chat-dropdown-logs-${chat.id}`}
              >
                <Logs /> {t('flow.log', 'Nhật ký & Đánh giá')}
              </DropdownMenuItem>
            </>
          }
          deleteItems={
            <>
              <DropdownMenuSeparator />
              <ConfirmDeleteDialog
                onOk={handleDelete}
                title={t('deleteModal.delChat')}
                content={{
                  node: (
                    <ConfirmDeleteDialogNode
                      avatar={{ avatar: chat.icon, name: chat.name }}
                      name={chat.name}
                    />
                  ),
                }}
              >
                <DropdownMenuItem
                  justifyBetween={false}
                  className="text-state-error"
                  onSelect={(e) => {
                    e.preventDefault();
                  }}
                  onClick={(e) => {
                    e.stopPropagation();
                  }}
                >
                  <Trash2 /> {t('common.delete')}
                </DropdownMenuItem>
              </ConfirmDeleteDialog>
            </>
          }
        />
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
