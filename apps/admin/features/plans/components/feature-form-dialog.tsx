"use client"

import * as React from "react"
import {
  ApiError,
  type FeatureCatalogItem,
  type FeatureValueType,
} from "@workspace/api-client"
import { Button } from "@workspace/ui/components/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import { Input } from "@workspace/ui/components/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@workspace/ui/components/select"
import { Switch } from "@workspace/ui/components/switch"
import { Textarea } from "@workspace/ui/components/textarea"
import { Loader2 } from "lucide-react"
import { toast } from "sonner"

import { api } from "@/lib/api"

const VALUE_TYPE_ITEMS = [
  { value: "boolean", label: "Boolean toggle (on/off)" },
  { value: "limit", label: "Numeric limit (-1 = unlimited)" },
]

export function FeatureFormDialog({
  open,
  feature,
  onOpenChange,
  onSaved,
}: {
  open: boolean
  feature: FeatureCatalogItem | null
  onOpenChange: (open: boolean) => void
  onSaved: () => void
}) {
  const isEditing = Boolean(feature)

  const [key, setKey] = React.useState("")
  const [name, setName] = React.useState("")
  const [description, setDescription] = React.useState("")
  const [valueType, setValueType] = React.useState<FeatureValueType>("boolean")
  const [category, setCategory] = React.useState("general")
  const [isAvailable, setIsAvailable] = React.useState(true)
  const [submitting, setSubmitting] = React.useState(false)

  React.useEffect(() => {
    if (!open) return
    if (feature) {
      setKey(feature.key)
      setName(feature.name)
      setDescription(feature.description ?? "")
      setValueType(feature.value_type)
      setCategory(feature.category || "general")
      setIsAvailable(feature.is_available)
    } else {
      setKey("")
      setName("")
      setDescription("")
      setValueType("boolean")
      setCategory("general")
      setIsAvailable(true)
    }
  }, [open, feature])

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!isEditing && !key.trim()) {
      toast.error("Feature key is required")
      return
    }
    if (!name.trim()) {
      toast.error("Feature name is required")
      return
    }
    setSubmitting(true)
    try {
      if (isEditing && feature) {
        await api.admin.updateFeature(feature.key, {
          name: name.trim(),
          description: description.trim(),
          value_type: valueType,
          category: category.trim().toLowerCase() || "general",
          is_available: isAvailable,
        })
        toast.success(`Updated feature "${name.trim()}"`)
      } else {
        await api.admin.createFeature({
          key: key.trim().toLowerCase(),
          name: name.trim(),
          description: description.trim(),
          value_type: valueType,
          category: category.trim().toLowerCase() || "general",
          is_available: isAvailable,
        })
        toast.success(`Added feature "${name.trim()}"`)
      }
      onOpenChange(false)
      onSaved()
    } catch (err) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to save feature",
      )
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={(next) => !submitting && onOpenChange(next)}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>
            {isEditing ? `Edit feature: ${feature?.key}` : "Add feature"}
          </DialogTitle>
          <DialogDescription className="text-xs">
            {isEditing
              ? "Update metadata, value type, or toggle live/soon status."
              : "Register a new feature key in the catalog so it appears immediately in the plan dropdown."}
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-1.5">
              <label className="text-xs font-medium">Key</label>
              <Input
                value={key}
                disabled={isEditing}
                onChange={(e) =>
                  setKey(
                    e.target.value.toLowerCase().replace(/[^a-z0-9_-]/g, ""),
                  )
                }
                placeholder="qr_branding"
                className="font-mono text-xs"
              />
            </div>
            <div className="space-y-1.5">
              <label className="text-xs font-medium">Name</label>
              <Input
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="Branded QR codes"
              />
            </div>
          </div>

          <div className="space-y-1.5">
            <label className="text-xs font-medium">Description</label>
            <Textarea
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              rows={2}
              placeholder="Add custom logos and colors to shared QR codes"
              className="resize-none"
            />
          </div>

          <div className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-1.5">
              <label className="text-xs font-medium">Value type</label>
              <Select
                value={valueType}
                onValueChange={(value) =>
                  setValueType((value as FeatureValueType) || "boolean")
                }
                items={VALUE_TYPE_ITEMS}
              >
                <SelectTrigger className="h-9 w-full text-xs">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {VALUE_TYPE_ITEMS.map((item) => (
                    <SelectItem
                      key={item.value}
                      value={item.value}
                      className="text-xs"
                    >
                      {item.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-1.5">
              <label className="text-xs font-medium">Category</label>
              <Input
                value={category}
                onChange={(e) =>
                  setCategory(
                    e.target.value.toLowerCase().replace(/[^a-z0-9_-]/g, ""),
                  )
                }
                placeholder="branding"
                className="font-mono text-xs"
              />
            </div>
          </div>

          <label className="flex items-center gap-2.5 rounded-xl border border-border/70 bg-muted/30 px-4 py-3 text-xs font-medium">
            <Switch checked={isAvailable} onCheckedChange={setIsAvailable} />
            <span>Live (available now, not marked &ldquo;Soon&rdquo;)</span>
          </label>

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              disabled={submitting}
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={submitting}>
              {submitting ? (
                <Loader2 className="mr-1.5 h-4 w-4 animate-spin" />
              ) : null}
              <span>{isEditing ? "Save changes" : "Add feature"}</span>
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
