import { HeartIcon, LockIcon, PaletteIcon, SmileIcon, UserIcon } from 'lucide-react';
import { useState, type ReactNode } from 'react';

import { AppearanceSection } from '@/components/settings/appearance-section';
import { AvatarSection } from '@/components/settings/avatar-section';
import { FavoritesSection } from '@/components/settings/favorites-section';
import { ProfileSection } from '@/components/settings/profile-section';
import { SecuritySection } from '@/components/settings/security-section';
import {
    Breadcrumb,
    BreadcrumbItem,
    BreadcrumbList,
    BreadcrumbPage,
    BreadcrumbSeparator,
} from '@/components/ui/breadcrumb';
import { Dialog, DialogContent, DialogDescription, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import {
    Sidebar,
    SidebarContent,
    SidebarGroup,
    SidebarGroupContent,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
    SidebarProvider,
} from '@/components/ui/sidebar';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import type { User } from '@/types/inertia';

/** Each section is a component of its own, listed here in the order it is shown. */
const sections = [
    { name: 'Profile', icon: UserIcon, Section: ProfileSection },
    { name: 'Avatar', icon: SmileIcon, Section: AvatarSection },
    { name: 'Favorites', icon: HeartIcon, Section: FavoritesSection },
    { name: 'Security', icon: LockIcon, Section: SecuritySection },
    { name: 'Appearance', icon: PaletteIcon, Section: AppearanceSection },
];

interface SettingsDialogProps {
    user: User;
    open: boolean;
    onOpenChange: (open: boolean) => void;
    /** The button that opens the dialog, and gets the focus back when it closes. */
    children: ReactNode;
}

export function SettingsDialog({ user, open, onOpenChange, children }: SettingsDialogProps) {
    const [selected, setSelected] = useState(sections[0].name);
    const { name, Section } = sections.find((section) => section.name === selected) ?? sections[0];

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <TooltipProvider>
                <Tooltip>
                    <TooltipTrigger asChild>
                        <DialogTrigger asChild>{children}</DialogTrigger>
                    </TooltipTrigger>
                    <TooltipContent side="bottom">
                        <Shortcut />
                    </TooltipContent>
                </Tooltip>
            </TooltipProvider>
            <DialogContent className="overflow-hidden p-0 md:max-h-[500px] md:max-w-[700px] lg:max-w-[800px]">
                <DialogTitle className="sr-only">Settings</DialogTitle>
                <DialogDescription className="sr-only">Manage your Account.</DialogDescription>
                <SidebarProvider className="h-[min(480px,calc(100svh-2rem))] min-h-0">
                    <Sidebar collapsible="none" className="hidden md:flex">
                        <SidebarContent>
                            <SidebarGroup>
                                <SidebarGroupContent>
                                    <SidebarMenu>
                                        {sections.map((section) => (
                                            <SidebarMenuItem key={section.name}>
                                                <SidebarMenuButton
                                                    isActive={section.name === name}
                                                    aria-current={section.name === name ? 'page' : undefined}
                                                    onClick={() => setSelected(section.name)}
                                                >
                                                    <section.icon />
                                                    <span>{section.name}</span>
                                                </SidebarMenuButton>
                                            </SidebarMenuItem>
                                        ))}
                                    </SidebarMenu>
                                </SidebarGroupContent>
                            </SidebarGroup>
                        </SidebarContent>
                    </Sidebar>
                    <main className="flex min-w-0 flex-1 flex-col">
                        <header className="flex h-16 shrink-0 items-center px-4">
                            <Breadcrumb>
                                <BreadcrumbList>
                                    <BreadcrumbItem>Settings</BreadcrumbItem>
                                    <BreadcrumbSeparator />
                                    <BreadcrumbItem>
                                        <BreadcrumbPage>{name}</BreadcrumbPage>
                                    </BreadcrumbItem>
                                </BreadcrumbList>
                            </Breadcrumb>
                        </header>
                        <ToggleGroup
                            type="single"
                            variant="outline"
                            size="sm"
                            aria-label="Settings section"
                            className="flex-wrap px-4 pb-4 md:hidden"
                            value={name}
                            // Pressing the current section again reports an empty value...
                            onValueChange={(value) => value && setSelected(value)}
                        >
                            {sections.map((section) => (
                                <ToggleGroupItem key={section.name} value={section.name}>
                                    {section.name}
                                </ToggleGroupItem>
                            ))}
                        </ToggleGroup>
                        <div className="flex flex-1 flex-col gap-4 overflow-y-auto p-4 pt-0">
                            <Section user={user} />
                        </div>
                    </main>
                </SidebarProvider>
            </DialogContent>
        </Dialog>
    );
}

// Only a tooltip shows this, so it is never rendered on the server, which has no navigator.
function Shortcut() {
    return `Settings ${/Mac|iPhone|iPad/.test(navigator.userAgent) ? '⌘,' : 'Ctrl+,'}`;
}
