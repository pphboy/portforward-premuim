# Frontend Skill

## UI 风格

### 苹果公司设计风格

- **极简主义**: 去除多余元素，保持界面干净
- **大量留白**: 元素之间保持充足空间
- **圆角**: 使用柔和的圆角（border-radius）
- **细腻的阴影**: 使用柔和的投影增加层次感
- **灰阶配色**: 以白色、灰色、黑色为主
- **字体**: 使用系统字体（-apple-system, SF Pro）
- **动画**: 平滑的过渡效果

### Tailwind CSS 配置建议

```javascript
// tailwind.config.js
module.exports = {
  theme: {
    extend: {
      borderRadius: {
        'xl': '12px',
        '2xl': '16px',
        '3xl': '24px',
      },
      boxShadow: {
        'soft': '0 2px 8px rgba(0, 0, 0, 0.08)',
        'medium': '0 4px 16px rgba(0, 0, 0, 0.12)',
        'strong': '0 8px 32px rgba(0, 0, 0, 0.16)',
      },
      colors: {
        'gray': {
          50: '#f9fafb',
          100: '#f3f4f6',
          200: '#e5e7eb',
          300: '#d1d5db',
          400: '#9ca3af',
          500: '#6b7280',
          600: '#4b5563',
          700: '#374151',
          800: '#1f2937',
          900: '#111827',
        },
      },
    },
  },
}
```

## 组件规范

### 按钮

```tsx
// Primary Button
<button className="px-4 py-2 bg-gray-900 text-white rounded-xl hover:bg-gray-800 transition-colors duration-200">
  Button
</button>

// Secondary Button  
<button className="px-4 py-2 bg-gray-100 text-gray-900 rounded-xl hover:bg-gray-200 transition-colors duration-200">
  Button
</button>
```

### 输入框

```tsx
<input 
  className="w-full px-4 py-3 bg-white border border-gray-200 rounded-xl focus:outline-none focus:ring-2 focus:ring-gray-200 focus:border-transparent transition-all duration-200"
  placeholder="Enter text..."
/>
```

### 卡片

```tsx
<div className="p-6 bg-white rounded-3xl shadow-soft border border-gray-100">
  Content
</div>
```

### 弹窗

```tsx
<div className="fixed inset-0 bg-black/20 backdrop-blur-sm flex items-center justify-center">
  <div className="bg-white rounded-3xl shadow-strong p-8 max-w-md w-full mx-4">
    Content
  </div>
</div>
```

## 布局原则

1. **最大宽度**: 内容区域不超过 1200px
2. **居中对齐**: 使用 `mx-auto`
3. **响应式**: 移动端优先设计
4. **间距**: 使用 4px 倍数（4, 8, 12, 16, 24, 32, 48, 64）

## 常用类名

- 容器: `max-w-7xl mx-auto px-4 sm:px-6 lg:px-8`
- 卡片: `bg-white rounded-2xl shadow-soft`
- 间距: `space-y-4`, `gap-4`
- 文字: `text-gray-900`, `text-gray-500`
- 按钮: `px-4 py-2 rounded-xl`
