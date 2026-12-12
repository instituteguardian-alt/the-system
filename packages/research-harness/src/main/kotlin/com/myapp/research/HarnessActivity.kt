package com.myapp.research

import android.os.Bundle
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import androidx.appcompat.app.AppCompatActivity

class HarnessActivity : AppCompatActivity() {
    external fun nativeFengShui(size: Long, alignment: Long, count: Long, tag: Int): Long
    external fun nativeFengShuiReport(handle: Long): String
    external fun nativeFengShuiFree(handle: Long)
    external fun nativeMemSnapshot(): String

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        val sizeIn = EditText(this).apply { hint = "size"; setText("256") }
        val alignIn = EditText(this).apply { hint = "alignment"; setText("64") }
        val countIn = EditText(this).apply { hint = "count"; setText("16") }
        val tagIn = EditText(this).apply { hint = "tag (0-255)"; setText("170") }
        val run = Button(this).apply { text = "Run feng shui" }
        val snap = Button(this).apply { text = "Snapshot maps" }
        val output = TextView(this).apply { textSize = 11f; text = "" }

        val layout = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(32, 32, 32, 32)
            addView(sizeIn); addView(alignIn); addView(countIn); addView(tagIn)
            addView(run); addView(snap)
            addView(ScrollView(this@HarnessActivity).apply { addView(output) })
        }
        setContentView(layout)

        run.setOnClickListener {
            val size = sizeIn.text.toString().toLongOrNull() ?: return@setOnClickListener
            val align = alignIn.text.toString().toLongOrNull() ?: return@setOnClickListener
            val count = countIn.text.toString().toLongOrNull() ?: return@setOnClickListener
            val tag = tagIn.text.toString().toIntOrNull() ?: 0
            val handle = nativeFengShui(size, align, count, tag)
            if (handle == 0L) {
                output.text = "feng shui failed"
                return@setOnClickListener
            }
            try {
                output.text = nativeFengShuiReport(handle)
            } finally {
                nativeFengShuiFree(handle)
            }
        }

        snap.setOnClickListener {
            output.text = nativeMemSnapshot()
        }
    }

    companion object {
        init { System.loadLibrary("harness") }
    }
}
