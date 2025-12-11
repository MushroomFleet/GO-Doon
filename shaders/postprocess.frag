#version 100

precision mediump float;

varying vec2 fragTexCoord;

uniform sampler2D texture0;
uniform float time;
uniform vec2 resolution;
uniform float sandstormIntensity;

// Color grading parameters
const vec3 colorTint = vec3(1.05, 1.0, 0.95);
const float contrast = 1.15;
const float saturation = 1.2;

// Bloom parameters
const float bloomThreshold = 0.8;
const float bloomIntensity = 0.3;

// Heat haze parameters
const float heatHazeStrength = 0.015;
const float heatHazeSpeed = 0.5;

float luminance(vec3 color) {
    return dot(color, vec3(0.299, 0.587, 0.114));
}

vec3 blur(sampler2D tex, vec2 uv, float strength) {
    vec3 result = vec3(0.0);
    float total = 0.0;

    for (float x = -2.0; x <= 2.0; x += 1.0) {
        for (float y = -2.0; y <= 2.0; y += 1.0) {
            vec2 offset = vec2(x, y) * strength / resolution;
            float weight = 1.0 / (1.0 + length(vec2(x, y)));
            result += texture(tex, uv + offset).rgb * weight;
            total += weight;
        }
    }

    return result / total;
}

vec2 heatHaze(vec2 uv) {
    float distortion = heatHazeStrength * (1.0 - sandstormIntensity);
    float wave1 = sin(uv.y * 20.0 + time * heatHazeSpeed) * distortion;
    float wave2 = cos(uv.x * 15.0 + time * heatHazeSpeed * 0.7) * distortion;

    return uv + vec2(wave1, wave2);
}

vec3 colorGrade(vec3 color) {
    // Apply tint
    color *= colorTint;

    // Contrast
    color = (color - 0.5) * contrast + 0.5;

    // Saturation
    float lum = luminance(color);
    color = mix(vec3(lum), color, saturation);

    // Vignette
    vec2 center = fragTexCoord - 0.5;
    float vignette = 1.0 - dot(center, center) * 0.5;
    color *= vignette;

    return color;
}

void main()
{
    // Apply heat haze distortion
    vec2 distortedUV = heatHaze(fragTexCoord);

    // Sample color
    vec3 color = texture(texture0, distortedUV).rgb;

    // Bloom effect
    float brightness = luminance(color);
    if (brightness > bloomThreshold) {
        vec3 bloom = (color - bloomThreshold) * bloomIntensity;
        color += bloom;
    }

    // Color grading
    color = colorGrade(color);

    // Sandstorm color shift
    vec3 sandColor = vec3(0.83, 0.65, 0.45);
    color = mix(color, sandColor, sandstormIntensity * 0.3);

    gl_FragColor = vec4(color, 1.0);
}
