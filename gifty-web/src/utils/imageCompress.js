/**
 * Compress an image File to a maximum dimension of maxPx (e.g. 2048px)
 * while keeping aspect ratio and quality ≥ 0.85.
 * Returns a new Blob (JPEG).
 */
export function compressImage(file, maxPx = 2048, quality = 0.85) {
    return new Promise((resolve, reject) => {
        const reader = new FileReader()
        reader.readAsDataURL(file)
        reader.onload = (e) => {
            const img = new Image()
            img.src = e.target.result
            img.onload = () => {
                let { width, height } = img

                // Only downscale, never upscale
                if (width <= maxPx && height <= maxPx) {
                    resolve(file)
                    return
                }

                const ratio = Math.min(maxPx / width, maxPx / height)
                width = Math.round(width * ratio)
                height = Math.round(height * ratio)

                const canvas = document.createElement('canvas')
                canvas.width = width
                canvas.height = height
                const ctx = canvas.getContext('2d')
                ctx.drawImage(img, 0, 0, width, height)

                canvas.toBlob(
                    (blob) => {
                        if (!blob) {
                            reject(new Error('Canvas toBlob failed'))
                            return
                        }
                        // Keep the original filename with .jpg extension
                        const newFile = new File(
                            [blob],
                            file.name.replace(/\.[^.]+$/, '.jpg'),
                            { type: 'image/jpeg' }
                        )
                        resolve(newFile)
                    },
                    'image/jpeg',
                    quality
                )
            }
            img.onerror = reject
        }
        reader.onerror = reject
    })
}

/**
 * Convert a File to base64 string (without the data: prefix)
 */
export function fileToBase64(file) {
    return new Promise((resolve, reject) => {
        const reader = new FileReader()
        reader.readAsDataURL(file)
        reader.onload = () => {
            // Strip "data:image/jpeg;base64," prefix
            const base64 = reader.result.split(',')[1]
            resolve(base64)
        }
        reader.onerror = reject
    })
}
